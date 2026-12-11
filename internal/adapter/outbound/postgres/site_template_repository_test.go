package postgres

import (
	"context"
	"os"
	"testing"

	"api/internal/core/domain"
)

// Save, list, rewrite and delete a template; runs against a migrated database only (LTEDU_TEST_DATABASE_URL)
func TestSiteTemplatesRoundTrip(t *testing.T) {
	dsn := os.Getenv("LTEDU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("LTEDU_TEST_DATABASE_URL not set")
	}
	c, err := New(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	ctx := context.Background()
	repo := NewInstitutionRepository(c)

	in := domain.SiteTemplate{Name: "Repo plantilla", Description: "prueba", UpdatedByName: "Tester", Site: domain.InstitutionSite{
		PrimaryColor: "#123456", HeroTitle: "Hola",
		Highlights: []domain.SiteHighlight{{Title: "A", Text: "B"}},
		Sections:   &domain.SiteSections{FAQ: domain.SiteSection{Enabled: true, Title: "Preguntas"}},
		Design:     &domain.SiteDesign{Style: "vivid", Order: []string{"faq"}},
		Hero:       &domain.SiteHero{Slides: []domain.SiteHeroSlide{}},
	}}
	saved, err := repo.SaveSiteTemplate(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.DeleteSiteTemplate(ctx, saved.ID) })
	if saved.ID == "" || saved.UpdatedAt.IsZero() || saved.Site.PrimaryColor != "#123456" || saved.Site.Design.Style != "vivid" || !saved.Site.Sections.Saved || saved.Site.Sections.FAQ.Title != "Preguntas" {
		t.Fatalf("saved: %+v", saved)
	}

	list, err := repo.SiteTemplates(ctx, 200)
	if err != nil || len(list) == 0 || list[0].ID != saved.ID {
		t.Fatalf("list: %v %+v", err, list)
	}

	in.ID, in.Name = saved.ID, "Renombrada"
	again, err := repo.SaveSiteTemplate(ctx, in)
	if err != nil || again.Name != "Renombrada" || again.ID != saved.ID {
		t.Fatalf("rewrite: %v %+v", err, again)
	}

	if _, err := repo.SaveSiteTemplate(ctx, domain.SiteTemplate{ID: "00000000-0000-7000-8000-000000000000", Name: "x"}); err != domain.ErrNotFound {
		t.Fatalf("missing id: %v", err)
	}
	if err := repo.DeleteSiteTemplate(ctx, saved.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteSiteTemplate(ctx, saved.ID); err != domain.ErrNotFound {
		t.Fatalf("second delete: %v", err)
	}
	if err := repo.DeleteSiteTemplate(ctx, "no-uuid"); err != domain.ErrNotFound {
		t.Fatalf("bad id: %v", err)
	}
}
