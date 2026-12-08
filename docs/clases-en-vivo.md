# Clases en vivo

Sesiones en vivo de tres orígenes, cada una con su anfitrión, que elige **dónde** ocurre la videollamada:

| Origen (`source`) | Se programa en                         | Anfitrión                           | Participantes                    |
| ----------------- | -------------------------------------- | ----------------------------------- | -------------------------------- |
| `class`           | Aula virtual → material «Sesión en vivo» | Docente del aula, dirección, coordinación | Estudiantes del grado (ítem publicado, unidad abierta) |
| `tutoring`        | Tutoría virtual → agendar (modalidad virtual) | Tutor de la sesión, dirección, coordinación | Estudiantes convocados |
| `psychology`      | Psicología → caso → Citas               | Psicología                          | El estudiante del caso           |

Proveedores (`provider`): `platform` (video dentro de ListerCore Edu con LiveKit; la API firma un token por persona y
sala `<source>-<id>`) o `meet` (enlace externo de Google Meet u otro servicio). Los participantes entran desde 15 minutos
antes hasta 30 minutos después del final; el anfitrión, cuando quiera. Cada clic en «Unirse» queda en `live.joins`
(asistencia de la llamada); el de un estudiante a una clase cuenta además como vista del ítem (participación, E5). En
las llamadas de la plataforma, los webhooks de LiveKit añaden la permanencia real (ver «Permanencia real»).

## Configuración

| Variable                    | Ejemplo                    | Nota                                             |
| --------------------------- | -------------------------- | ------------------------------------------------ |
| `APP__LIVEKIT__URL`         | `wss://live.listercore.es` | Vacía: solo se ofrece Google Meet                |
| `APP__LIVEKIT__API_KEY`     | `APIxxxx`                  |                                                  |
| `APP__LIVEKIT__API_SECRET`  | (secreto)                  | Firma HS256 de los tokens                         |

Local: `make livekit/start` (LiveKit en modo dev, `ws://localhost:7880`, `devkey` / `secret`, ya en `.env.example`).
Producción: un servidor LiveKit propio (puertos 7880 TCP con TLS, 7881 TCP y 7882 UDP abiertos) o LiveKit Cloud.

## Permanencia real (webhooks de LiveKit)

El anfitrión ve, por asistente, uno de dos tipos de registro (`Attendee.attendance_kind`):

| Tipo               | Qué significa                                                                 | Panel                                       |
| ------------------ | ----------------------------------------------------------------------------- | ------------------------------------------- |
| `verified_livekit` | LiveKit confirmó al menos una conexión: entrada, salida, reconexiones y tiempo | «42 min en sala · 2 conexiones», «En sala»   |
| `link_click`       | Solo el clic en «Unirse»: Google Meet, o plataforma sin conexión confirmada    | «Solo clic en enlace» / «Sin conexión confirmada» |

- Endpoint: `POST /api/v1/webhooks/livekit`. Verifica la firma de LiveKit sobre el cuerpo raw (JWT HS256 con
  `iss` = `APP__LIVEKIT__API_KEY`, firmado con `APP__LIVEKIT__API_SECRET`, claim `sha256` del cuerpo). Respuestas:
  `200` (`ok`, `duplicate`, `ignored`), `400` cuerpo ilegible, `401` firma inválida, `413` más de 1 MiB, `503` LiveKit
  sin configurar, `500` solo si falla la base de datos (LiveKit reintenta).
- Eventos leídos: `participant_joined`, `participant_left`, `participant_connection_aborted`, `room_finished`. El
  resto se ignora.
- La sala se identifica por su nombre (`<source>-<id>`), la persona por su identidad (id de usuario) y la institución
  por la fila de `live.joins` que creó el clic. Una identidad sin clic previo se ignora.
- Cada conexión es una fila de `live.participant_sessions` (clave `participant.sid`); `live.webhook_events` evita
  aplicar dos veces el mismo evento. El tiempo es la unión de los intervalos de conexión (dos pestañas no suman
  doble) y se guarda en `live.joins.verified_seconds`.
- Una conexión sin salida informada se cierra con `room_finished`. Si tampoco llega, cuenta solo hasta el fin
  planificado + 30 minutos (o 30 minutos tras conectarse) y el panel la marca como «salida estimada». Ninguna
  conexión pasa de 6 horas.

### Configurar LiveKit para enviar los webhooks

LiveKit firma con la clave de `webhook.api_key`, que debe ser la misma de `APP__LIVEKIT__API_KEY`. La API no es
pública: LiveKit y la API deben compartir red.

```yaml
# livekit.yaml del servidor (o su contenido en la variable LIVEKIT_CONFIG)
keys:
  <APP__LIVEKIT__API_KEY>: <APP__LIVEKIT__API_SECRET>
webhook:
  api_key: <APP__LIVEKIT__API_KEY>
  urls:
    - http://<host-interno-de-la-api>:<APP__HOST__PORT>/api/v1/webhooks/livekit
```

Local (LiveKit de `compose.yml` en modo `--dev`, API con `make dev` en el puerto 5050): definir para el servicio
`livekit` la variable `LIVEKIT_CONFIG` con `webhook: {api_key: devkey, urls: [http://host.docker.internal:5050/api/v1/webhooks/livekit]}`
(en Linux, además `extra_hosts: ["host.docker.internal:host-gateway"]`).

Comprobar: entrar como estudiante a una sesión «En la plataforma», salir a los 2 minutos y ver «2 min en sala» en el
panel de asistentes del anfitrión.
