package service

import (
	"slices"
	"strings"

	"api/internal/core/domain"
)

// Extended Design System (design.tokens) and the panel level (design.customizationLevel). Only the platform superadmin
// reaches this with a design (SaveSite drops it for anyone else). Empty or "inherit" values are dropped so the stored
// JSONB stays compact, and a site that never set a token stores nothing new

// tokenChoice trims one closed choice of a token catalog; "inherit" reads as empty. ok is false outside the catalog
func tokenChoice(v *string, catalog string) bool {
	*v = strings.TrimSpace(*v)
	if *v == "inherit" {
		*v = ""
	}
	return *v == "" || slices.Contains(domain.SiteTokenOptions[catalog], *v)
}

// normalizeCustomizationLevel accepts an empty level (read as advanced) or one of the catalog
func normalizeCustomizationLevel(d *domain.SiteDesign, fields map[string]string) {
	d.CustomizationLevel = strings.TrimSpace(d.CustomizationLevel)
	if d.CustomizationLevel != "" && !slices.Contains(domain.SiteCustomizationLevels, d.CustomizationLevel) {
		fields["design.customizationLevel"] = "Elige uno de los niveles de personalización disponibles."
	}
}

// normalizeDesignTokens checks every group of design.tokens, reports the first wrong value of each under
// "design.tokens.<group>" and drops the groups (and the whole tokens) left with nothing set
func normalizeDesignTokens(d *domain.SiteDesign, fields map[string]string) {
	t := d.Tokens
	if t == nil {
		return
	}
	if t.Colors != nil {
		c := t.Colors
		for _, v := range []*string{&c.Secondary, &c.Background, &c.Surface, &c.TextPrimary, &c.TextSecondary, &c.Border, &c.Success, &c.Warning, &c.Error, &c.HeroText} {
			*v = strings.ToLower(strings.TrimSpace(*v))
			if *v == "inherit" {
				*v = ""
			}
			if *v != "" && !siteColorPattern.MatchString(*v) {
				fields["design.tokens.colors"] = "Los colores de la paleta deben usar el formato #rrggbb."
			}
		}
		if *c == (domain.SiteColorTokens{}) {
			t.Colors = nil
		}
	}
	if t.Typography != nil {
		ty := t.Typography
		if !tokenChoices([]tokenField{{&ty.FontFamily, "fontFamily"}, {&ty.HeadingScale, "headingScale"}, {&ty.BodyScale, "bodyScale"},
			{&ty.HeadingWeight, "headingWeight"}, {&ty.LineHeight, "lineHeight"}, {&ty.LetterSpacing, "letterSpacing"}, {&ty.TextAlign, "textAlign"}}) {
			fields["design.tokens.typography"] = "Hay una opción tipográfica que no existe."
		}
		if *ty == (domain.SiteTypographyTokens{}) {
			t.Typography = nil
		}
	}
	if t.Spacing != nil {
		sp := t.Spacing
		if !tokenChoices([]tokenField{{&sp.PaddingScale, "scale3"}, {&sp.MarginScale, "scale3"}, {&sp.GapScale, "scale3"},
			{&sp.SectionSpacing, "sectionSpacing"}, {&sp.ContainerWidth, "containerWidth"}, {&sp.ContainerPadding, "scale3"}}) {
			fields["design.tokens.spacing"] = "Hay una opción de espaciado que no existe."
		}
		if *sp == (domain.SiteSpacingTokens{}) {
			t.Spacing = nil
		}
	}
	if t.Surface != nil {
		su := t.Surface
		if !tokenChoices([]tokenField{{&su.Shadow, "shadow"}, {&su.GridDensity, "gridDensity"}, {&su.ZIndexStrategy, "zIndexStrategy"},
			{&su.TransitionStyle, "transitionStyle"}, {&su.AnimationDuration, "animationDuration"}}) {
			fields["design.tokens.surface"] = "Hay una opción de superficie o movimiento que no existe."
		}
		if *su == (domain.SiteSurfaceTokens{}) {
			t.Surface = nil
		}
	}
	if *t == (domain.SiteDesignTokens{}) {
		d.Tokens = nil
	}
}

// tokenField is one choice of a token group and the catalog it takes its value from
type tokenField struct {
	value   *string
	catalog string
}

// tokenChoices normalizes every choice of a group (all of them, so valid ones still trim) and tells whether all exist
func tokenChoices(list []tokenField) bool {
	ok := true
	for _, f := range list {
		if !tokenChoice(f.value, f.catalog) {
			ok = false
		}
	}
	return ok
}
