package service

import (
	"testing"

	"api/internal/core/domain"
)

func TestNormalizeAnnouncementBarEmptyDesign(t *testing.T) {
	d := &domain.SiteDesign{}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	if len(fields) != 0 {
		t.Fatalf("expected no validation errors for legacy empty design, got %v", fields)
	}
	if d.AnnouncementBar.Enabled || len(d.AnnouncementBar.Items) != 0 {
		t.Fatalf("expected disabled empty announcementBar, got %+v", d.AnnouncementBar)
	}
}

func TestNormalizeAnnouncementBarValidAllKinds(t *testing.T) {
	items := []domain.SiteAnnouncementItem{
		{ID: "info-1", Kind: "static", Source: "manual", Text: "Bienvenidos al año escolar", Status: "active"},
		{ID: "cta-1", Kind: "cta", Source: "manual", Text: "Matrícula abierta", CTA: domain.SiteAnnouncementCTA{Label: "Postular", Href: "/contact", Style: "pill"}, Status: "active"},
		{ID: "cd-1", Kind: "countdown", Source: "manual", Text: "Cierre de admisión", EndAt: "2026-12-31T23:59", Timezone: "America/Lima", Status: "active"},
		{ID: "cp-1", Kind: "coupon", Source: "manual", Text: "Descuento por pronto pago", CouponCode: "EDU2027", Status: "active"},
		{ID: "car-1", Kind: "carousel", Status: "active", Slides: []domain.SiteAnnouncementSlide{{Source: "manual", Text: "Slide 1"}, {Source: "manual", Text: "Slide 2"}}},
		{ID: "mar-1", Kind: "marquee", Source: "manual", Text: "Inicio de clases 1 de marzo", Status: "active"},
		{ID: "prog-1", Kind: "progress", Source: "manual", Text: "Vacantes cubiertas", Progress: domain.SiteAnnouncementProgress{Current: 18, Target: 30, Unit: "vacantes"}, Status: "active"},
		{ID: "flt-1", Kind: "floating_bottom", Source: "manual", Text: "Atención en línea", Position: "above_header", Status: "active"},
	}
	d := &domain.SiteDesign{AnnouncementBar: domain.SiteAnnouncementBar{Enabled: true, Items: items}}
	fields := map[string]string{}
	normalizeDesign(d, fields)
	if len(fields) != 0 {
		t.Fatalf("expected valid items to pass, got errors: %v", fields)
	}
	if d.AnnouncementBar.Items[7].Position != "bottom" {
		t.Fatalf("expected floating_bottom to force position=bottom, got %q", d.AnnouncementBar.Items[7].Position)
	}
}

func TestNormalizeAnnouncementBarRejectsUnsafeAndInvalid(t *testing.T) {
	cases := []struct {
		name string
		item domain.SiteAnnouncementItem
	}{
		{name: "javascript href", item: domain.SiteAnnouncementItem{ID: "xss-1", Kind: "cta", Source: "manual", Text: "Hola", CTA: domain.SiteAnnouncementCTA{Label: "Ir", Href: "javascript:alert(1)"}, Status: "active"}},
		{name: "protocol relative href", item: domain.SiteAnnouncementItem{ID: "open-1", Kind: "cta", Source: "manual", Text: "Hola", CTA: domain.SiteAnnouncementCTA{Label: "Ir", Href: "//evil.com"}, Status: "active"}},
		{name: "invalid hex color", item: domain.SiteAnnouncementItem{ID: "clr-1", Kind: "static", Source: "manual", Text: "Hola", BgColor: "red", Status: "inactive"}},
		{name: "invalid timezone", item: domain.SiteAnnouncementItem{ID: "tz-1", Kind: "static", Source: "manual", Text: "Hola", Timezone: "Mars/Olympus", Status: "inactive"}},
		{name: "end before start", item: domain.SiteAnnouncementItem{ID: "win-1", Kind: "static", Source: "manual", Text: "Hola", StartAt: "2026-12-10T10:00", EndAt: "2026-12-09T10:00", Status: "scheduled"}},
		{name: "carousel too few slides", item: domain.SiteAnnouncementItem{ID: "car-min", Kind: "carousel", Status: "active", Slides: []domain.SiteAnnouncementSlide{{Source: "manual", Text: "Solo uno"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &domain.SiteDesign{AnnouncementBar: domain.SiteAnnouncementBar{Enabled: true, Items: []domain.SiteAnnouncementItem{tc.item}}}
			fields := map[string]string{}
			normalizeDesign(d, fields)
			if fields["design.announcementBar"] == "" {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}

func TestNormalizeAnnouncementBarRejectsDuplicateIDsAndTooManyItems(t *testing.T) {
	dup := &domain.SiteDesign{AnnouncementBar: domain.SiteAnnouncementBar{
		Enabled: true,
		Items: []domain.SiteAnnouncementItem{
			{ID: "same-id", Kind: "static", Source: "manual", Text: "A", Status: "inactive"},
			{ID: "same-id", Kind: "static", Source: "manual", Text: "B", Status: "inactive"},
		},
	}}
	fields := map[string]string{}
	normalizeDesign(dup, fields)
	if fields["design.announcementBar"] == "" {
		t.Fatal("expected duplicate id error")
	}

	many := make([]domain.SiteAnnouncementItem, domain.MaxSiteAnnouncements+1)
	for i := range many {
		many[i] = domain.SiteAnnouncementItem{ID: "id-" + itoa(i), Kind: "static", Source: "manual", Text: "X", Status: "inactive"}
	}
	over := &domain.SiteDesign{AnnouncementBar: domain.SiteAnnouncementBar{Enabled: true, Items: many}}
	fields2 := map[string]string{}
	normalizeDesign(over, fields2)
	if fields2["design.announcementBar"] == "" {
		t.Fatal("expected max items error")
	}
}
