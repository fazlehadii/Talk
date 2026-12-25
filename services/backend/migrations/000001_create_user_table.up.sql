CREATE TABLE users (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username TEXT NOT NULL CHECK (char_length(trim(username)) BETWEEN 3 AND 30),
    email TEXT NOT NULL CHECK (
        char_length(email) <= 254
        AND email ~* '^[^@\s]+@[^@\s]+\.[^@\s]+$'
    ),
    pw_hash TEXT,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_username_lower_idx ON users (LOWER(username));
CREATE UNIQUE INDEX users_email_lower_idx ON users (LOWER(email));
CREATE INDEX users_name_idx ON users (name);