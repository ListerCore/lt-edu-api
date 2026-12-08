package service

import (
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // Ensure IANA timezones like America/Lima work on minimal hosts
	"unicode/utf8"

	"api/internal/core/domain"
)

var (
	announcementIDPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
	announcementUTMPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]*$`)
)

// normalizeAnnouncementBar validates and normalizes the Announcement Bar module inside SiteDesign.
// Empty/absent items remain valid so legacy sites with design = {} continue working unchanged.
func normalizeAnnouncementBar(bar *domain.SiteAnnouncementBar, fields map[string]string) {
	if bar.Items == nil {
		bar.Items = []domain.SiteAnnouncementItem{}
	}
	if len(bar.Items) > domain.MaxSiteAnnouncements {
		fields["design.announcementBar"] = "Hasta " + itoa(domain.MaxSiteAnnouncements) + " barras de anuncios configuradas."
		return
	}

	clean := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	too := func(v string, max int) bool { return utf8.RuneCountInString(v) > max }
	seenIDs := make(map[string]bool, len(bar.Items))

	for i := range bar.Items {
		it := &bar.Items[i]
		it.ID = strings.ToLower(strings.TrimSpace(it.ID))
		if !announcementIDPattern.MatchString(it.ID) {
			fields["design.announcementBar"] = "Cada barra necesita un identificador de campaña válido (letras minúsculas, números, guiones; máximo 48 caracteres)."
			continue
		}
		if seenIDs[it.ID] {
			fields["design.announcementBar"] = "No puede haber dos barras con el mismo identificador de campaña (" + it.ID + ")."
			continue
		}
		seenIDs[it.ID] = true

		it.Kind = defaultOr(strings.TrimSpace(it.Kind), "static")
		if !slices.Contains(domain.SiteAnnouncementKinds, it.Kind) {
			fields["design.announcementBar"] = "Hay una barra con un tipo no válido."
			continue
		}
		it.Source = defaultOr(strings.TrimSpace(it.Source), "manual")
		if !slices.Contains(domain.SiteAnnouncementSources, it.Source) {
			fields["design.announcementBar"] = "Hay una barra con una fuente de datos no válida."
			continue
		}
		it.Icon = strings.TrimSpace(it.Icon)
		if it.Icon != "" && !slices.Contains(domain.SiteAnnouncementIcons, it.Icon) {
			fields["design.announcementBar"] = "Hay una barra con un ícono no válido."
			continue
		}

		it.Badge = clean(it.Badge)
		it.Text = clean(it.Text)
		it.MobileText = clean(it.MobileText)
		it.CouponCode = strings.TrimSpace(it.CouponCode)
		it.ExpiredText = clean(it.ExpiredText)
		it.Progress.Unit = clean(it.Progress.Unit)

		if too(it.Badge, 24) || too(it.Text, 160) || too(it.MobileText, 100) || too(it.CouponCode, 32) || too(it.ExpiredText, 120) || too(it.Progress.Unit, 24) {
			fields["design.announcementBar"] = "Se superó el límite de caracteres en una barra de anuncios (texto máximo 160, móvil 100, badge 24)."
			continue
		}

		it.CTA.Label = clean(it.CTA.Label)
		it.CTA.Href = strings.TrimSpace(it.CTA.Href)
		it.CTA.Style = defaultOr(strings.TrimSpace(it.CTA.Style), "pill")
		if too(it.CTA.Label, 36) {
			fields["design.announcementBar"] = "El texto del botón de la barra admite hasta 36 caracteres."
			continue
		}
		if !slices.Contains(domain.SiteAnnouncementCTAStyles, it.CTA.Style) {
			fields["design.announcementBar"] = "El estilo del botón de la barra no es válido."
			continue
		}
		if it.CTA.Href != "" && (too(it.CTA.Href, 300) || !siteHrefPattern.MatchString(it.CTA.Href)) {
			fields["design.announcementBar"] = "El enlace del botón debe empezar con https://, / o #."
			continue
		}

		defaultSurface := "brand"
		if it.Kind == "status" {
			defaultSurface = "semantic"
		}
		it.Surface = defaultOr(strings.TrimSpace(it.Surface), defaultSurface)
		it.SemanticTone = defaultOr(strings.TrimSpace(it.SemanticTone), "info")
		it.BgColor = strings.ToLower(strings.TrimSpace(it.BgColor))
		it.TextColor = strings.ToLower(strings.TrimSpace(it.TextColor))
		it.Alignment = defaultOr(strings.TrimSpace(it.Alignment), "center")
		it.ThemeMode = defaultOr(strings.TrimSpace(it.ThemeMode), "adaptive")

		if !slices.Contains(domain.SiteAnnouncementSurfaces, it.Surface) ||
			!slices.Contains(domain.SiteAnnouncementTones, it.SemanticTone) ||
			!slices.Contains(domain.SiteAnnouncementAlignments, it.Alignment) ||
			!slices.Contains(domain.SiteAnnouncementThemes, it.ThemeMode) {
			fields["design.announcementBar"] = "La apariencia de una barra tiene valores no válidos."
			continue
		}
		if (it.BgColor != "" && !siteColorPattern.MatchString(it.BgColor)) || (it.TextColor != "" && !siteColorPattern.MatchString(it.TextColor)) {
			fields["design.announcementBar"] = "Los colores personalizados de la barra deben usar formato #rrggbb."
			continue
		}

		it.Position = defaultOr(strings.TrimSpace(it.Position), "above_header")
		if it.Kind == "floating_bottom" {
			it.Position = "bottom"
		}
		it.ScrollBehavior = defaultOr(strings.TrimSpace(it.ScrollBehavior), "static")
		it.DismissDuration = defaultOr(strings.TrimSpace(it.DismissDuration), "24h")
		if it.RotationSeconds == 0 {
			it.RotationSeconds = domain.DefaultAnnouncementRotateS
		}
		if !slices.Contains(domain.SiteAnnouncementPositions, it.Position) ||
			!slices.Contains(domain.SiteAnnouncementScrolls, it.ScrollBehavior) ||
			!slices.Contains(domain.SiteAnnouncementDismissDurations, it.DismissDuration) {
			fields["design.announcementBar"] = "La posición o comportamiento de cierre de una barra no es válido."
			continue
		}
		if it.RotationSeconds < 4 || it.RotationSeconds > 15 {
			fields["design.announcementBar"] = "El tiempo de rotación del carrusel debe estar entre 4 y 15 segundos."
			continue
		}

		it.Status = defaultOr(strings.TrimSpace(it.Status), "inactive")
		if !slices.Contains(domain.SiteAnnouncementStatuses, it.Status) {
			fields["design.announcementBar"] = "El estado de una barra debe ser activa, programada o inactiva."
			continue
		}
		if it.Priority < 0 {
			it.Priority = 0
		} else if it.Priority > 1000 {
			it.Priority = 1000
		}

		it.Timezone = defaultOr(strings.TrimSpace(it.Timezone), domain.DefaultAnnouncementTZ)
		loc, err := time.LoadLocation(it.Timezone)
		if err != nil {
			fields["design.announcementBar"] = "La zona horaria de la barra no es válida (" + it.Timezone + ")."
			continue
		}
		it.StartAt = strings.TrimSpace(it.StartAt)
		it.EndAt = strings.TrimSpace(it.EndAt)
		var startT, endT time.Time
		if it.StartAt != "" {
			t, ok := parseAnnouncementTime(it.StartAt, loc)
			if !ok {
				fields["design.announcementBar"] = "La fecha de inicio de la barra no tiene formato válido (YYYY-MM-DDTHH:mm)."
				continue
			}
			it.StartAt = t.In(loc).Format("2006-01-02T15:04")
			startT = t
		}
		if it.EndAt != "" {
			t, ok := parseAnnouncementTime(it.EndAt, loc)
			if !ok {
				fields["design.announcementBar"] = "La fecha de fin de la barra no tiene formato válido (YYYY-MM-DDTHH:mm)."
				continue
			}
			it.EndAt = t.In(loc).Format("2006-01-02T15:04")
			endT = t
		}
		if !startT.IsZero() && !endT.IsZero() && !startT.Before(endT) {
			fields["design.announcementBar"] = "La fecha de fin debe ser posterior a la fecha de inicio."
			continue
		}

		it.Device = defaultOr(strings.TrimSpace(it.Device), "all")
		it.Audience = defaultOr(strings.TrimSpace(it.Audience), "all")
		it.UtmCampaign = strings.TrimSpace(it.UtmCampaign)
		if !slices.Contains(domain.SiteAnnouncementDevices, it.Device) || !slices.Contains(domain.SiteAnnouncementAudiences, it.Audience) {
			fields["design.announcementBar"] = "La segmentación por dispositivo o audiencia no es válida."
			continue
		}
		if too(it.UtmCampaign, 64) || !announcementUTMPattern.MatchString(it.UtmCampaign) {
			fields["design.announcementBar"] = "El parámetro utm_campaign admite hasta 64 caracteres alfanuméricos, puntos o guiones."
			continue
		}
		if it.Kind != "status" {
			it.AllowOnProtected = false
		}

		it.IncludePaths = normalizeAnnouncementPaths(it.IncludePaths, fields)
		it.ExcludePaths = normalizeAnnouncementPaths(it.ExcludePaths, fields)

		slides := make([]domain.SiteAnnouncementSlide, 0, len(it.Slides))
		for _, sl := range it.Slides {
			sl.Source = defaultOr(strings.TrimSpace(sl.Source), "manual")
			sl.Text = clean(sl.Text)
			sl.MobileText = clean(sl.MobileText)
			sl.CTALabel = clean(sl.CTALabel)
			sl.CTAHref = strings.TrimSpace(sl.CTAHref)
			if sl.Source == "manual" && sl.Text == "" && sl.MobileText == "" && sl.CTALabel == "" && sl.CTAHref == "" {
				continue
			}
			if !slices.Contains(domain.SiteAnnouncementSources, sl.Source) {
				fields["design.announcementBar"] = "Un mensaje del carrusel usa una fuente de datos no válida."
				break
			}
			if too(sl.Text, 160) || too(sl.MobileText, 100) || too(sl.CTALabel, 36) {
				fields["design.announcementBar"] = "Un mensaje del carrusel supera el límite de caracteres."
				break
			}
			if sl.CTAHref != "" && (too(sl.CTAHref, 300) || !siteHrefPattern.MatchString(sl.CTAHref)) {
				fields["design.announcementBar"] = "El enlace de un mensaje del carrusel debe empezar con https://, / o #."
				break
			}
			slides = append(slides, sl)
		}
		if len(slides) > domain.MaxSiteAnnouncementSlides {
			fields["design.announcementBar"] = "El carrusel admite hasta " + itoa(domain.MaxSiteAnnouncementSlides) + " mensajes."
			continue
		}
		it.Slides = slides

		// Active and scheduled bars must have the required content for their kind
		if it.Status != "inactive" {
			if it.Status == "scheduled" && (it.StartAt == "" || it.EndAt == "") {
				fields["design.announcementBar"] = "Las barras programadas necesitan fecha de inicio y fin."
				continue
			}
			switch it.Kind {
			case "carousel":
				if len(it.Slides) < domain.MinSiteAnnouncementSlides {
					fields["design.announcementBar"] = "El carrusel requiere entre 2 y 4 mensajes."
				} else {
					for _, sl := range it.Slides {
						if sl.Source == "manual" && sl.Text == "" {
							fields["design.announcementBar"] = "Cada mensaje manual del carrusel necesita su texto."
							break
						}
					}
				}
			default:
				if it.Source == "manual" && it.Text == "" {
					fields["design.announcementBar"] = "Escribe el mensaje de la barra o elige una fuente automática."
				}
			}
			switch it.Kind {
			case "cta":
				if it.CTA.Label == "" || (it.CTA.Href == "" && it.Source == "manual") {
					fields["design.announcementBar"] = "Las barras con botón (CTA) requieren etiqueta y enlace."
				}
			case "countdown":
				if it.EndAt == "" {
					fields["design.announcementBar"] = "Las barras con cuenta regresiva requieren fecha y hora de fin."
				}
			case "coupon":
				if it.CouponCode == "" {
					fields["design.announcementBar"] = "Las barras con cupón requieren un código copiable."
				}
			case "progress":
				if it.Progress.Target <= 0 || it.Progress.Current < 0 {
					fields["design.announcementBar"] = "Las barras de progreso requieren una meta mayor a cero."
				}
			}
		}
	}
}

func defaultOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func parseAnnouncementTime(raw string, loc *time.Location) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t, true
		}
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func normalizeAnnouncementPaths(paths []string, fields map[string]string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if utf8.RuneCountInString(p) > 120 || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
			fields["design.announcementBar"] = "Las rutas de segmentación deben empezar con / (por ejemplo /contact o /news*)."
			continue
		}
		out = append(out, p)
	}
	if len(out) > domain.MaxSiteAnnouncementPaths {
		fields["design.announcementBar"] = "Máximo " + itoa(domain.MaxSiteAnnouncementPaths) + " rutas por regla de segmentación."
	}
	return out
}
