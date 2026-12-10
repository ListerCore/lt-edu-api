DROP TABLE live.webhook_events;
DROP TABLE live.participant_sessions;
ALTER TABLE live.joins
    DROP COLUMN verified_last_at,
    DROP COLUMN verified_first_at,
    DROP COLUMN verified_sessions,
    DROP COLUMN verified_seconds;
