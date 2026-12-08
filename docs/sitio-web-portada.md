# Sitio web: portada (Hero)

La portada es la primera pantalla de la página de inicio de una institución (Configuración › Sitio web). La
plataforma elige **qué tipo de portada** se muestra; dirección edita **su contenido**. Los dos tipos usan los mismos
datos que la institución ya guardó, así que cambiar de tipo no exige llenar nada nuevo.

## Tipos de portada (`design.variants.hero`)

| Valor            | Nombre en el panel        | Composición                                                                                         |
| ---------------- | ------------------------- | --------------------------------------------------------------------------------------------------- |
| `cover`          | Fondo completo            | Por defecto. La imagen de portada ocupa la pantalla, bajo la barra superior, con los textos encima. Muestra los **3 primeros** destacados |
| `split_showcase` | Dividido con multimedia   | Dos columnas: propuesta, promoción, destacados y botones a la izquierda; fotos o videos con controles a la derecha. En móvil se apilan |

Un valor vacío, ausente o desconocido se lee como `cover`: los sitios guardados antes de existir la opción no cambian.
Se agregan más tipos registrándolos en `domain.SiteVariants["hero"]` (API) y en `SITE_HERO_VARIANTS` (lt-edu-app), y
despachándolos en `features/public/landing/components/institution-hero.tsx`.

## Permisos

| Quién                         | Tipo de portada (`design`) | Contenido (textos, destacados, `hero`) |
| ----------------------------- | -------------------------- | --------------------------------------- |
| Superadmin de la plataforma   | Sí (pestaña «Diseño del sitio») | Sí                                  |
| Dirección (`canEdit`)         | No: la API conserva el `design` guardado, mande lo que mande | Sí (pestaña «Contenido › Portada») |
| Resto de roles                | No                         | Solo lectura                            |

La regla vive en `keepPlatformLook` (`internal/core/service/institution_site.go`): para quien no es superadmin, el
logo, los colores y todo `design` (estilo, orden y variantes, la portada incluida) quedan como estaban. El contenido de
la portada dividida está en su propia columna (`iam.institution_sites.hero`, migración `0046`) precisamente para que
dirección pueda editarlo sin tocar `design`.

## Datos y armado automático

`split_showcase` no necesita configuración extra: cada parte cae a un dato que el sitio ya tiene.

| Parte de la portada dividida | Dato                                   | Si está vacío                                                       |
| ---------------------------- | -------------------------------------- | ------------------------------------------------------------------- |
| Etiqueta superior            | `heroBadge`                            | `tagline`                                                           |
| Título (`<h1>`)              | `heroTitle` (`*palabras*` con el degradado de la marca) | `displayName` → nombre registrado de la institución (nunca el de la plataforma) |
| Subtítulo                    | `heroSubtitle` (conserva los saltos de línea) | `description`                                                 |
| Banda de promoción           | `hero.promo`                           | No se muestra si está desactivada o sin valor                       |
| Tarjetas destacadas (1–4)    | `highlights[]` (`title`, `text`, `icon` opcional) | Sin tarjetas si no hay; sin íconos si ninguna tiene uno (las que no tengan toman una estrella si otras sí) |
| Botón principal              | `hero.primaryCta`                      | «Matricúlate hoy» (EBR, EBA, EBE), «Inscríbete hoy» (CEPRE), «Postula hoy» (IEST), hacia `#matricula` si la sección de matrícula se muestra, si no a `/contact` |
| Botón de WhatsApp            | `whatsappNumber` + `whatsappMessage`   | No se muestra: nunca se usa el número de la plataforma              |
| Multimedia                   | `hero.slides` (1–3)                    | La imagen de portada subida (`heroImage`); sin ella, una tarjeta con el logo sobre el degradado de la marca |
| Escudo sobre la multimedia   | `logoUrl`                              | Sin escudo                                                          |

Colores, esquinas y sombras salen de los tokens de la marca (`--brand*`, `--hero-name`) y del estilo
(`[data-site-style]` → `--site-radius*`, `--site-shadow`, `--site-card*`), en tema claro y oscuro.

## Campos editables y validación

Contrato: `Site.hero` (`SiteHero`, campo 30) y `SiteHighlight.icon` en `proto/ltedu/institution/v1/institution.proto`.
La API valida todo (`validateSite`, `validateHero`); el panel repite las reglas comunes para ahorrar un viaje.

| Campo                     | Regla                                                                                     | Error en          |
| ------------------------- | ----------------------------------------------------------------------------------------- | ----------------- |
| `heroSubtitle`            | Hasta 300 caracteres; espacios recortados por línea, saltos de línea conservados          | `heroSubtitle`    |
| `highlights`              | Hasta 4; título obligatorio (40), texto (120), `icon` del catálogo de beneficios o vacío  | `highlights`      |
| `hero.promo`              | `label` 40, `oldValue` 30, `value` 30, `note` 60; activada exige `value`                  | `hero.promo`      |
| `hero.primaryCta.label`   | Hasta 40                                                                                  | `hero.primaryCta` |
| `hero.primaryCta.href`    | `https://…`, ruta propia (`/`, `/contact`) o ancla (`#matricula`); nunca `//host`, `\`, `http:`, `javascript:` ni `data:` | `hero.primaryCta` |
| `hero.primaryCta.icon`    | `pen`, `send`, `log-in`, `calendar`, `phone` o vacío                                      | `hero.primaryCta` |
| `hero.slides`             | Hasta 3; `kind` `image` o `video`; `url` y `posterUrl` solo `https://` (archivo directo, sin páginas ni iframes); `alt` hasta 120 y obligatorio en imágenes | `hero.slides` |

Guardar sin `hero` (paneles anteriores) conserva el guardado. Un `hero` ilegible en la base se lee como vacío.

## Multimedia en el sitio público

- Marco con proporción fija (`aspect-video`, `16/10` en escritorio) para no mover la página mientras carga.
- Flechas, puntos y contador `n/m` solo con más de un elemento; reproducir/pausar y sonido solo en videos; pantalla
  completa donde el navegador la permite (en iPhone, la del propio video).
- Nada rota solo. El video empieza silenciado (`muted`, `playsInline`, `preload="metadata"`) salvo que el visitante pida
  menos movimiento o ahorro de datos, y se detiene al pasar a otro elemento.
- Controles con nombres accesibles en español y foco visible; el cambio de elemento se anuncia a lectores de pantalla.

## Despliegue

La migración es `0046_institution_site_hero` porque `0041`–`0045` están ocupadas en otras ramas. golang-migrate no
aplica una migración de número menor que la versión actual de la base: **fusiona esas ramas (o renumera) antes de
aplicar la `0046` en un entorno compartido**, o sus migraciones se saltarán. El `down` falla a propósito mientras un
sitio tenga 4 destacados.
