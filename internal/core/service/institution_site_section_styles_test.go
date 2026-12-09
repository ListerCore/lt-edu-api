package service

import (
	"encoding/json"
	"strings"
	"testing"

	"api/internal/core/domain"
)

// A design saved before the visual editor ({} or without sectionStyles) reads, validates and stores again unchanged
func TestSectionStylesBackwardCompatible(t *testing.T) {
	for _, raw := range []string{`{}`, `{"style":"modern","order":["benefits"],"variants":{"benefits":"grid"}}`} {
		var d domain.SiteDesign
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			t.Fatal(err)
		}
		in := domain.InstitutionSite{Design: &d}
		if fields := validateSite(&in); len(fields) > 0 {
			t.Fatalf("%s: unexpected errors %v", raw, fields)
		}
		out, _ := json.Marshal(in.Design)
		if strings.Contains(string(out), "sectionStyles") {
			t.Errorf("%s: stored design grew a sectionStyles key: %s", raw, out)
		}
	}
}

func TestSectionStylesNormalize(t *testing.T) {
	in := domain.InstitutionSite{Design: &domain.SiteDesign{SectionStyles: map[string]domain.SiteSectionStyle{
		"benefits": {Align: " center ", Width: "inherit", TitleSize: "xl", Background: "custom", BackgroundColor: "#0F172A", CardBackground: "surface", CardBackgroundColor: "#ffffff",
			Mobile: &domain.SiteSectionResponsive{Columns: "2", Media: "hide"}, Tablet: &domain.SiteSectionResponsive{Columns: "auto"}},
		// Everything inherited: dropped so the JSONB does not grow
		"faq": {Align: "inherit", Desktop: &domain.SiteSectionResponsive{}},
	}}}
	if fields := validateSite(&in); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	st, ok := in.Design.SectionStyles["benefits"]
	if !ok || st.Align != "center" || st.Width != "" || st.BackgroundColor != "#0f172a" || st.CardBackgroundColor != "" {
		t.Errorf("benefits = %+v", st)
	}
	if st.Tablet != nil || st.Mobile == nil || st.Mobile.Columns != "2" {
		t.Errorf("responsive = tablet %+v mobile %+v", st.Tablet, st.Mobile)
	}
	if _, ok := in.Design.SectionStyles["faq"]; ok {
		t.Errorf("an all-inherited block should be dropped: %+v", in.Design.SectionStyles)
	}
}

func TestSectionStylesRejects(t *testing.T) {
	cases := map[string]domain.SiteSectionStyle{
		"unknown option":         {Align: "justify"},
		"bad color":              {TextColor: "red"},
		"custom without color":   {Background: "custom"},
		"too many mobile cols":   {Mobile: &domain.SiteSectionResponsive{Columns: "3"}},
		"too many desktop cols":  {Desktop: &domain.SiteSectionResponsive{Columns: "5"}},
		"unknown responsive val": {Tablet: &domain.SiteSectionResponsive{Media: "blink"}},
		"css injection":          {AccentColor: "#fff;background:url(x)"},
	}
	for name, st := range cases {
		in := domain.InstitutionSite{Design: &domain.SiteDesign{SectionStyles: map[string]domain.SiteSectionStyle{"benefits": st}}}
		if fields := validateSite(&in); fields["design.sectionStyles.benefits"] == "" {
			t.Errorf("%s: expected an error, got %v", name, fields)
		}
	}
	in := domain.InstitutionSite{Design: &domain.SiteDesign{SectionStyles: map[string]domain.SiteSectionStyle{"hero": {Align: "left"}}}}
	if fields := validateSite(&in); fields["design.sectionStyles"] == "" {
		t.Errorf("unknown block: expected an error, got %v", fields)
	}
}

func TestSectionImages(t *testing.T) {
	ok := domain.InstitutionSite{Sections: &domain.SiteSections{
		Benefits:   domain.SiteSection{Enabled: true, Title: "B", ImageURL: " https://res.cloudinary.com/x/a.jpg ", Items: []domain.SiteSectionItem{{Key: "star", Title: "T", ImageURL: "https://cdn.example.com/a.png"}}},
		Enrollment: domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "step", Title: "Paso", ImageURL: "https://cdn.example.com/s.png"}}},
	}}
	if fields := validateSite(&ok); len(fields) > 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	if ok.Sections.Benefits.ImageURL != "https://res.cloudinary.com/x/a.jpg" {
		t.Errorf("image not trimmed: %q", ok.Sections.Benefits.ImageURL)
	}
	for _, bad := range []string{"javascript:alert(1)", "data:image/png;base64,AAAA", "http://example.com/a.png", "/a.png", "https://exa mple.com/a.png", "https://user:pw@example.com/a.png"} {
		in := domain.InstitutionSite{Sections: &domain.SiteSections{Benefits: domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "star", Title: "T", ImageURL: bad}}}}}
		if fields := validateSite(&in); fields["sections.benefits"] == "" {
			t.Errorf("%q: expected an error", bad)
		}
		sec := domain.InstitutionSite{Sections: &domain.SiteSections{FAQ: domain.SiteSection{ImageURL: bad}}}
		if fields := validateSite(&sec); fields["sections.faq"] == "" {
			t.Errorf("section %q: expected an error", bad)
		}
	}
	// Requirements and questions carry no image
	for _, s := range []domain.SiteSections{
		{Enrollment: domain.SiteSection{Items: []domain.SiteSectionItem{{Key: "requirement", Title: "DNI", ImageURL: "https://cdn.example.com/a.png"}}}},
		{FAQ: domain.SiteSection{Items: []domain.SiteSectionItem{{Title: "¿?", Text: "Sí", ImageURL: "https://cdn.example.com/a.png"}}}},
	} {
		in := domain.InstitutionSite{Sections: &s}
		if fields := validateSite(&in); len(fields) == 0 {
			t.Errorf("expected an error for an image on an item without images: %+v", s)
		}
	}
}

// Dirección (not the platform superadmin) never changes the design: SaveSite drops it, section styles included
func TestDirectorCannotWriteSectionStyles(t *testing.T) {
	stored := domain.InstitutionSite{Design: &domain.SiteDesign{Style: "modern"}}
	in := domain.InstitutionSite{Design: &domain.SiteDesign{Style: "vivid", SectionStyles: map[string]domain.SiteSectionStyle{"benefits": {Align: "center"}}}}
	keepPlatformLook(&in, stored)
	if in.Design != nil {
		t.Fatalf("design should be left out (kept as stored), got %+v", in.Design)
	}
}

func TestNormalizeSectionStylesAcceptsExtendedMediaModes(t *testing.T) {
	modes := []string{"hover_reveal", "hover_caption", "image_only"}
	positions := []string{"cover_card", "section_bg", "section_split"}
	for i, mode := range modes {
		pos := positions[i]
		fields := map[string]string{}
		d := &domain.SiteDesign{
			SectionStyles: map[string]domain.SiteSectionStyle{
				"benefits": {MediaMode: mode, MediaPosition: pos},
			},
		}
		normalizeSectionStyles(d, fields)
		if len(fields) > 0 {
			t.Fatalf("unexpected errors for %s/%s: %v", mode, pos, fields)
		}
		got := d.SectionStyles["benefits"]
		if got.MediaMode != mode || got.MediaPosition != pos {
			t.Fatalf("got %q/%q, want %q/%q", got.MediaMode, got.MediaPosition, mode, pos)
		}
	}
}
