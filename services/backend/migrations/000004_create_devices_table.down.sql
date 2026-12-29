ALTER TABLE sessions
    DROP CONSTRAINT IF EXISTS sessions_device_id_fkey,
    ALTER COLUMN device_id DROP NOT NULL;

DROP TABLE IF EXISTS devices;