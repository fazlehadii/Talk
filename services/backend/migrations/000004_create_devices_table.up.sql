CREATE TABLE devices (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_token_hash BYTEA NOT NULL UNIQUE,
    user_agent TEXT NOT NULL,
    last_seen_user_agent TEXT,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX devices_user_id_idx ON devices (user_id);

ALTER TABLE sessions
    ALTER COLUMN device_id SET NOT NULL,
    ADD FOREIGN KEY (device_id)
        REFERENCES devices(id)
        ON DELETE CASCADE;