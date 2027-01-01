package main

import (
	"log"

	"github.com/fazlehadii/talk/services/backend/internal/auth"
	"github.com/gin-gonic/gin"
)

func main() {
	_ = godotenv.Load()

	privKey, err := auth.LoadPrivateKeyFromEnv("PRIVATE_JWT_SIGNING_KEY")
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	r := gin.Default()
	auth.RegisterRoutes(r)

	r.Run(":8080")
}
