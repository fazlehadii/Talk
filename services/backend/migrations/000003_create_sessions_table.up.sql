CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id UUID, -- NOT NULL REFERENCES devices(id) ON DELETE CASCADE -- apply after making devices table
    current_refresh_token_hash TEXT NOT NULL UNIQUE,
    previous_refresh_token_hash TEXT UNIQUE,
    created_ip INET NOT NULL,
    last_ip INET NOT NULL,
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX one_active_session_per_device
    ON sessions (user_id, device_id)
    WHERE revoked_at IS NULL;
CREATE INDEX sessions_user_id_idx ON sessions (user_id);