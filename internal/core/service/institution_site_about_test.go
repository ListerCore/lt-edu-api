package service

import (
	"testing"

	"api/internal/core/domain"
)

// The "Nosotros" page drops blank items, keeps valid ones and reports unknown kinds and unsafe links
func TestNormalizeAbout(t *testing.T) {
	d := &domain.SiteDesign{About: &domain.SiteAboutPage{
		Enabled: true,
		Title:   "  Nosotros  ",
		Sections: []domain.SiteAboutSection{
			{Kind: "advantages", Enabled: true, Items: []domain.SiteAboutItem{{Title: "Flexible"}, {}}},
		},
	}}
	fields := map[string]string{}
	normalizeAbout(d, fields)
	if len(fields) != 0 {
		t.Fatalf("unexpected errors: %v", fields)
	}
	if d.About.Title != "Nosotros" || len(d.About.Sections[0].Items) != 1 {
		t.Fatalf("not normalized: %+v", d.About)
	}

	bad := &domain.SiteDesign{About: &domain.SiteAboutPage{Sections: []domain.SiteAboutSection{{Kind: "nope", CTAHref: "javascript:alert(1)"}}}}
	fields = map[string]string{}
	normalizeAbout(bad, fields)
	if fields["design.about"] == "" {
		t.Fatal("expected an error for an unknown kind")
	}
}

// The header keeps known menu keys once and rejects malformed colors
func TestNormalizeHeader(t *testing.T) {
	d := &domain.SiteDesign{Header: &domain.SiteHeaderStyle{NavOrder: []string{"news", "news", "x", "about"}, ButtonBg: "#ABCDEF"}}
	fields := map[string]string{}
	normalizeHeader(d, fields)
	if len(fields) != 0 || len(d.Header.NavOrder) != 2 || d.Header.ButtonBg != "#abcdef" {
		t.Fatalf("not normalized: %+v %v", d.Header, fields)
	}
	d.Header.ButtonText = "red"
	normalizeHeader(d, fields)
	if fields["design.header"] == "" {
		t.Fatal("expected a color error")
	}
}

// Rich fields: blank bullets and photos are dropped, an unknown tone or button style is reported
func TestNormalizeAboutRich(t *testing.T) {
	d := &domain.SiteDesign{About: &domain.SiteAboutPage{
		PeopleImages:  []string{"https://example.com/a.webp", " "},
		SubnavActions: []domain.SiteAboutItem{{Title: "Sé socio", Href: "/contact", Tag: "gold"}},
		Sections: []domain.SiteAboutSection{{
			Kind: "intro", Tone: "dark", Bullets: []string{"Uno", " "},
			Feature: &domain.SiteAboutFeature{Bullets: []string{"", "Dos"}, LinkHref: "/about#registro"},
		}},
	}}
	fields := map[string]string{}
	normalizeAbout(d, fields)
	s := d.About.Sections[0]
	if len(fields) != 0 || len(d.About.PeopleImages) != 1 || len(s.Bullets) != 1 || len(s.Feature.Bullets) != 1 {
		t.Fatalf("not normalized: %+v %v", d.About, fields)
	}
	d.About.Sections[0].Tone = "neon"
	d.About.SubnavActions[0].Tag = "pink"
	fields = map[string]string{}
	normalizeAbout(d, fields)
	if fields["design.about"] == "" {
		t.Fatal("expected an error for an unknown tone")
	}
}
