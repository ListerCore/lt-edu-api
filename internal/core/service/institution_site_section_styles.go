package service

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"api/internal/core/domain"
)

// Visual editor of the home blocks (design.sectionStyles) and the optional images of their content. Only the platform
// superadmin reaches this with a design (SaveSite drops it for anyone else); empty values follow the site style

var sectionStyleColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// sectionImageMax is the longest image address a block or a card takes
const sectionImageMax = 500

// cleanSectionImage trims an optional image address; it must be an absolute https URL (no javascript:, data: or
// relative paths) without spaces or quotes
func cleanSectionImage(raw string) (string, bool) {
	v := strings.TrimSpace(raw)
	if v == "" || isSiteMediaName(v) {
		return v, true
	}
	if utf8.RuneCountInString(v) > sectionImageMax || strings.ContainsAny(v, " \t\r\n\"'<>`\\") {
		return v, false
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return v, false
	}
	return v, true
}

// styleChoice trims one closed choice; "inherit" reads as empty. ok is false for a value outside the catalog
func styleChoice(v *string, catalog string) bool {
	*v = strings.TrimSpace(*v)
	if *v == "inherit" {
		*v = ""
	}
	return *v == "" || slices.Contains(domain.SiteSectionStyleOptions[catalog], *v)
}

// styleColor lowercases an optional #rrggbb color
func styleColor(v *string) bool {
	*v = strings.ToLower(strings.TrimSpace(*v))
	return *v == "" || sectionStyleColor.MatchString(*v)
}

// normalizeSectionStyles keeps the styles of the known blocks, empties what follows the style (blocks left with
// nothing set are dropped, so the stored design does not grow) and reports the first wrong value of each block under
// "design.sectionStyles.<block>"
func normalizeSectionStyles(d *domain.SiteDesign, fields map[string]string) {
	if len(d.SectionStyles) == 0 {
		d.SectionStyles = nil
		return
	}
	out := map[string]domain.SiteSectionStyle{}
	for key, st := range d.SectionStyles {
		key = strings.TrimSpace(key)
		field := "design.sectionStyles." + key
		if !slices.Contains(domain.SiteSectionStyleKeys, key) {
			fields["design.sectionStyles"] = "Hay estilos de una sección que no existe."
			continue
		}
		if msg := normalizeSectionStyle(&st); msg != "" {
			fields[field] = msg
			continue
		}
		if st != (domain.SiteSectionStyle{}) {
			out[key] = st
		}
	}
	if len(out) == 0 {
		out = nil
	}
	d.SectionStyles = out
}

func normalizeSectionStyle(st *domain.SiteSectionStyle) string {
	choices := []struct {
		value   *string
		catalog string
	}{
		{&st.Align, "align"}, {&st.Width, "width"}, {&st.Padding, "spacing"}, {&st.Gap, "spacing"},
		{&st.MediaMode, "mediaMode"}, {&st.MediaPosition, "mediaPosition"}, {&st.IconStyle, "iconStyle"},
		{&st.IconShape, "iconShape"}, {&st.IconSize, "size3"}, {&st.ImageAspect, "imageAspect"},
		{&st.ImageFit, "imageFit"}, {&st.ImageRadius, "radius"}, {&st.TitleSize, "titleSize"},
		{&st.TitleWeight, "titleWeight"}, {&st.SubtitleSize, "size3"}, {&st.BodySize, "size3"},
		{&st.Background, "background"}, {&st.CardBackground, "cardBackground"}, {&st.CardRadius, "radius"},
		{&st.Border, "border"}, {&st.Shadow, "shadow"},
	}
	for _, c := range choices {
		if !styleChoice(c.value, c.catalog) {
			return "Hay una opción de diseño que no existe en esta sección."
		}
	}
	for _, c := range []*string{&st.BackgroundColor, &st.CardBackgroundColor, &st.TextColor, &st.MutedColor, &st.AccentColor} {
		if !styleColor(c) {
			return "Los colores personalizados deben usar el formato #rrggbb."
		}
	}
	// A custom fill needs its color; a color without the custom fill is left over from an earlier choice
	if st.Background == "custom" && st.BackgroundColor == "" || st.CardBackground == "custom" && st.CardBackgroundColor == "" {
		return "Elige el color del fondo personalizado."
	}
	if st.Background != "custom" {
		st.BackgroundColor = ""
	}
	if st.CardBackground != "custom" {
		st.CardBackgroundColor = ""
	}
	for size, r := range map[string]**domain.SiteSectionResponsive{"desktop": &st.Desktop, "tablet": &st.Tablet, "mobile": &st.Mobile} {
		if msg := normalizeSectionResponsive(r, domain.SiteSectionMaxColumns[size]); msg != "" {
			return msg
		}
	}
	return ""
}

func normalizeSectionResponsive(r **domain.SiteSectionResponsive, maxColumns int) string {
	if *r == nil {
		return ""
	}
	v := *r
	v.Columns = strings.TrimSpace(v.Columns)
	if v.Columns == "auto" || v.Columns == "inherit" {
		v.Columns = ""
	}
	if v.Columns != "" {
		n, err := strconv.Atoi(v.Columns)
		if err != nil || n < 1 || n > maxColumns {
			return "Elige entre 1 y " + itoa(maxColumns) + " columnas para ese tamaño de pantalla."
		}
	}
	if !styleChoice(&v.Align, "align") || !styleChoice(&v.Media, "media") || !styleChoice(&v.Padding, "padding2") {
		return "Hay una opción responsiva que no existe en esta sección."
	}
	if *v == (domain.SiteSectionResponsive{}) {
		*r = nil
	}
	return ""
}
