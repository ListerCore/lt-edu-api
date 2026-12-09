-- Configuración › Auditoría › Accesos (M15 C4): sign-in history in audit.events under module 'access'. One row per
-- active institution where the account holds a role; unknown emails leave no row. Still append-only (0026)
ALTER TABLE audit.events DROP CONSTRAINT events_action_check;
ALTER TABLE audit.events ADD CONSTRAINT events_action_check
    CHECK (action IN ('create', 'update', 'delete', 'status', 'grant', 'revoke', 'other',
                      'sign_in', 'sign_in_failed', 'sign_out', 'lockout'));

-- "Todos los módulos" leaves sign-ins out (they outnumber the changes); this keeps that list as cheap as before
CREATE INDEX idx_audit_events_changes ON audit.events (institution_id, created_at DESC, id DESC)
    WHERE module <> 'access';
