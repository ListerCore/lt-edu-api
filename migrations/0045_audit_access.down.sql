-- Keeps the access rows already written (nothing is deleted): NOT VALID only refuses new ones
DROP INDEX IF EXISTS audit.idx_audit_events_changes;
ALTER TABLE audit.events DROP CONSTRAINT events_action_check;
ALTER TABLE audit.events ADD CONSTRAINT events_action_check
    CHECK (action IN ('create', 'update', 'delete', 'status', 'grant', 'revoke', 'other')) NOT VALID;
