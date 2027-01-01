package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory     uint32 = 19 * 1024
	threads    uint8  = 1
	iterations uint32 = 3
	keyLength  uint32 = 32
)

func HashPassword(pwStr string) string {
	salt := make([]byte, 16)
	rand.Read(salt)

	key := argon2.IDKey([]byte(pwStr), salt, iterations, memory, threads, keyLength)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)

	hash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, iterations, threads, b64Salt, b64Key)

	return hash
}

func VerifyPassword(pwStr string, encodedPHCStr string) (bool, error) {
	splitPHC := strings.Split(encodedPHCStr, "$")
	if len(splitPHC) != 6 || splitPHC[1] != "argon2id" {
		return false, errors.New("invalid PHC hash format")
	}

	encodedSalt := splitPHC[4]
	encodedHash := splitPHC[5]

	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(splitPHC[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, err
	}

	decodedSalt, err := base64.RawStdEncoding.DecodeString(encodedSalt)
	if err != nil {
		return false, err
	}

	decodedHash, err := base64.RawStdEncoding.DecodeString(encodedHash)
	if err != nil {
		return false, err
	}

	newHash := argon2.IDKey([]byte(pwStr), decodedSalt, t, m, p, uint32(len(decodedHash)))

	if subtle.ConstantTimeCompare(decodedHash, newHash) == 1 {
		return true, nil
	}

	return false, nil
}
