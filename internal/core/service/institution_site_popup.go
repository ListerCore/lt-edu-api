package service

import (
	"slices"
	"strings"

	"api/internal/core/domain"
)

// normalizePopup checks the look of the home pop-up (design.popup). A missing popup stays missing (the site keeps the
// default look); empty values take their default, numbers are clamped to their range, and an unknown option or a
// malformed color is reported under "design.popup"
func normalizePopup(d *domain.SiteDesign, fields map[string]string) {
	p := d.Popup
	if p == nil {
		return
	}
	choices := []struct {
		value   *string
		catalog []string
	}{
		{&p.Variant, domain.SitePopupVariants},
		{&p.BorderWidth, domain.SitePopupBorderWidths},
		{&p.BorderStyle, domain.SitePopupBorderStyles},
		{&p.BackdropMode, domain.SitePopupBackdropModes},
	}
	for _, c := range choices {
		*c.value = strings.TrimSpace(*c.value)
		if *c.value == "" {
			*c.value = c.catalog[0]
			continue
		}
		if !slices.Contains(c.catalog, *c.value) {
			fields["design.popup"] = "Hay una opción del pop-up que no existe."
		}
	}
	for _, color := range []*string{&p.BorderColor, &p.BackdropTintColor} {
		*color = strings.ToLower(strings.TrimSpace(*color))
		if *color != "" && !siteColorPattern.MatchString(*color) {
			fields["design.popup"] = "Los colores del pop-up deben usar el formato #rrggbb."
		}
	}
	p.BorderRadius = clampInt(p.BorderRadius, 0, domain.MaxSitePopupRadius)
	p.BackdropBlurAmount = clampInt(p.BackdropBlurAmount, 0, domain.MaxSitePopupBlur)
	p.BackdropOpacity = clampInt(p.BackdropOpacity, 0, domain.MaxSitePopupOpacity)
}

func clampInt(v, lo, hi int) int {
	return max(lo, min(hi, v))
}
