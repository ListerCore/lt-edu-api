# Sitio web › Anuncios (pop-up de la portada)

Configuración visual del pop-up (modal) que aparece al entrar a la portada pública con los comunicados destacados.

## Qué es y qué no es

- **Contenido**: siempre sale de Comunicados (`comms.announcements`): públicos y dentro de su vigencia
  (`featured_from`/`featured_until`), con su botón `Ir`/`Continuar` y `cta_url`. Se gestiona en
  `/dashboard/announcements`, que no cambió.
- **Aspecto**: `iam.institution_sites.design → popup` (jsonb, mensaje proto `SitePopupStyle`, `SiteDesign.popup = 7`).
  Lo edita solo el superadmin de plataforma (como el resto de `design`) en Configuración › Sitio web › **Anuncios**.
- **No** es la Barra de anuncios (`design.announcementBar`), que sigue en «Diseño del sitio».

## Esquema `design.popup`

| Campo | Valores | Por defecto (= aspecto original) |
| :-- | :-- | :-- |
| `variant` | `auto` · `info` · `flyer` · `split` · `urgent` · `promo` | `auto` |
| `borderRadius` | 0–40 (px) | 12 |
| `borderWidth` | `none` · `thin` (1 px) · `medium` (2 px) · `thick` (4 px) | `thin` |
| `borderStyle` | `solid` · `dashed` · `double` (mín. 3 px) | `solid` |
| `borderColor` | `#rrggbb` o vacío (borde del tema) | vacío |
| `backdropMode` | `none` · `dim` · `blur` · `blur_dim` | `blur_dim` |
| `backdropBlurAmount` | 0–24 (px) | 4 |
| `backdropTintColor` | `#rrggbb` o vacío (negro) | vacío |
| `backdropOpacity` | 0–90 (%) | 10 |

Validación (`internal/core/service/institution_site_popup.go`): opciones fuera de catálogo o colores mal formados →
error en `design.popup`; números fuera de rango se recortan; vacíos toman el primer valor del catálogo. Sin `popup`
(sitios guardados antes) no se crea nada: el modal se ve exactamente como antes.

## Plantillas

| Clave | Layout | Sin imagen |
| :-- | :-- | :-- |
| `auto` | Diseño original (portada 16:9 arriba + texto); los avisos (`alert`) usan `urgent` | original |
| `info` | Ícono del tipo, título y texto | — |
| `flyer` | Imagen completa (afiche vertical) + texto mínimo + botón | `info` |
| `split` | Imagen izquierda / texto derecha (apilado en móvil) | `info` |
| `urgent` | Franja «Aviso importante», título grande, botón destacado | — |
| `promo` | Imagen con la fecha límite resaltada encima | `info` |

Front: `lib/site-popup.ts` (catálogos, `resolveSitePopupStyle`, `popupLayoutOf`, `popupFrameStyles`),
`features/public/news/components/site-popup-body.tsx` y `site-popup-dialog.tsx` (compartidos por la portada y la vista
previa), `features/protected/settings/components/site-popup*.tsx` / `site-popups-tab.tsx`.

Accesibilidad: el modal publicado sigue siendo el `Dialog` (base-ui): `ESC` cierra, el foco queda atrapado y vuelve al
cerrar; ←/→ en el carrusel. Con `backdropMode = none` el velo es transparente pero sigue bloqueando la página.

## Imágenes de Comunicados → WebP

Al adjuntar imágenes a un comunicado, el navegador las convierte a WebP con `lib/image-to-webp.ts` antes de subirlas:
lado mayor ≤ 1920 px, presupuesto 1,5 MB, calidad 0.92 → 0.70 solo si hace falta (encoder nativo; WASM `@jsquash/webp`
en Safari). Acepta JPG/PNG/WebP/AVIF/BMP. Si el navegador no puede convertir, un JPG/PNG/WebP ≤ 5 MB se sube tal cual
(comportamiento previo). Los PDF no cambian. El límite de la API (5 MB por imagen) no cambió.

## Despliegue

Sin migraciones. Cambio aditivo de proto: desplegar API y app juntas o API primero (una app vieja ignora `popup`; una
API vieja descarta el campo).
