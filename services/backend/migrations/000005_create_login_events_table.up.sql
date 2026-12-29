CREATE TABLE login_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    device_id UUID REFERENCES devices(id) ON DELETE SET NULL,
    session_id UUID REFERENCES sessions(id) ON DELETE SET NULL,
    ip INET NOT NULL,
    country TEXT,
    city TEXT,
    status TEXT NOT NULL,          -- 'success' | 'failed' | 'flagged'
    flagged BOOLEAN NOT NULL DEFAULT false,
    flag_reason TEXT,              -- 'new_location' | 'impossible_travel' | 'unrecognized_device' | 'refresh_reuse' | 'password_reset'
    failure_reason TEXT,           -- 'bad_password' | 'stepup_failed' | etc.
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX login_events_user_id_idx ON login_events (user_id, created_at DESC);