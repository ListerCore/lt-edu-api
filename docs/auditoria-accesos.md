# Auditoría de accesos (M15 C4)

Historial de inicios de sesión, intentos fallidos, bloqueos y cierres de sesión en Configuración › Auditoría › **Accesos**.
Diseño completo: `TECHNICAL_RFC.md` del proyecto (auditoria-accesos).

## Dónde se guarda

`audit.events` (append-only, `0026`), con `module = 'access'`. La migración `0045_audit_access` amplía el `CHECK` de
`action` y crea el índice parcial `idx_audit_events_changes` (lista «Todos los módulos» sin accesos).

| `action` | Cuándo | `entity` / `entity_id` | `changes` |
| :--- | :--- | :--- | :--- |
| `sign_in` | Sesión creada (contraseña, Google, app autenticadora o código de recuperación) | `session` / id de `iam.sessions` | `ip`, `user_agent`, `method` |
| `sign_in_failed` | Contraseña incorrecta, cuenta sin contraseña, cuenta suspendida, código 2FA incorrecto, demasiados códigos | `account` / id de la cuenta | `ip`, `user_agent`, `method`, `reason`, `attempts` |
| `lockout` | El fallo que alcanza 5 intentos y bloquea la cuenta 15 min | `account` / id de la cuenta | `ip`, `user_agent`, `attempts`, `locked_until` |
| `sign_out` | `POST /api/v1/auth/sign-out` con sesión válida | `session` / id de la sesión | `ip`, `user_agent` |

`reason`: `invalid_password`, `password_not_set`, `account_suspended`, `invalid_code`, `too_many_codes`.
`method`: `password`, `google`, `totp`, `recovery_code`.

## Instituciones (multi-tenant)

`AuditRepository.RecordAccess` escribe **una fila por institución activa** donde la cuenta tiene rol, con el rol que
tiene en esa institución (la sesión puede cambiar de rol sin volver a iniciar sesión, así que da acceso a todas). Una
cuenta solo con rol de plataforma deja una fila con `institution_id NULL`; una cuenta sin roles no deja ninguna.
Los intentos con correos inexistentes no dejan filas. La lectura sigue siendo `ListAuditEvents` con
`module = "access"`: solo dirección (y superadmin), siempre sobre la institución del rol activo.

## Garantías

- Nunca se guardan contraseñas, tokens (ni su hash), challenges, códigos 2FA ni el correo escrito.
- `AuditService.RecordAccess` escribe en segundo plano (timeout 5 s, `recover`): un fallo de la BD de auditoría nunca
  bloquea, retrasa ni cambia la respuesta de login/logout; solo deja un log `access event not recorded` sin IP ni UA.
- Intentos durante un bloqueo vigente, cierres forzados (reset/cambio de contraseña, suspensión) y sesiones que
  expiran no se registran (decisiones D-03 y D-04 del RFC).

## Pruebas

- `internal/core/service/access_audit_test.go`: flujos, privacidad, resiliencia e IDOR.
- `internal/adapter/outbound/postgres/audit_access_repository_test.go`: fan-out, append-only, bloqueo concurrente y
  filtros (requiere `LTEDU_TEST_DATABASE_URL`).
