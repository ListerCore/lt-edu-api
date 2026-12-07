package postgres

import (
	"context"
	"os"
	"strings"
	"testing"

	"api/internal/core/domain"
)

// Runs against a migrated database only: LTEDU_TEST_DATABASE_URL=postgres://... go test ./internal/adapter/outbound/postgres/
func TestSiteSectionsAndPublicStructure(t *testing.T) {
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
	exec := func(sql string) {
		if _, err := c.pool.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`DELETE FROM iam.institutions WHERE slug = 'repo-site'`)
	t.Cleanup(func() { exec(`DELETE FROM iam.institutions WHERE slug = 'repo-site'`) })
	exec(`INSERT INTO iam.institutions (slug, name, kind) VALUES ('repo-site', 'Repo Site', 'eba')`)
	academic := NewAcademicRepository(c)
	inst, err := academic.InstitutionBySlug(ctx, "repo-site")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewInstitutionRepository(c)

	// No site yet: empty, unsaved sections
	site, err := repo.Site(ctx, inst.ID)
	if err != nil || site.Sections == nil || site.Sections.Saved {
		t.Fatalf("site = %+v, %v", site, err)
	}
	// Saving without sections stores '{}': still unsaved
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA"}); err != nil || site.Sections.Saved {
		t.Fatalf("site = %+v, %v", site.Sections, err)
	}
	sections := &domain.SiteSections{
		FAQ: domain.SiteSection{Enabled: true, Title: "Preguntas", Items: []domain.SiteSectionItem{{Title: "¿Es oficial?", Text: "Sí."}}},
		CTA: domain.SiteSection{Enabled: false, Title: "¿Listo?"},
	}
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA", Sections: sections}); err != nil {
		t.Fatal(err)
	}
	if !site.Sections.Saved || site.Sections.FAQ.Items[0].Title != "¿Es oficial?" || site.Sections.CTA.Enabled {
		t.Fatalf("sections = %+v", site.Sections)
	}
	// Saving again without sections keeps them
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA Repo"}); err != nil || !site.Sections.Saved || site.Sections.FAQ.Title != "Preguntas" {
		t.Fatalf("sections not kept: %+v, %v", site.Sections, err)
	}

	// Design: stored as given, kept when left out
	design := &domain.SiteDesign{Style: "minimal", Order: []string{"faq", "benefits"}, Variants: map[string]string{"faq": "simple"}}
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA", Design: design}); err != nil || site.Design.Style != "minimal" {
		t.Fatalf("design = %+v, %v", site.Design, err)
	}
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA"}); err != nil || site.Design.Variants["faq"] != "simple" || len(site.Design.Order) != 2 {
		t.Fatalf("design not kept: %+v, %v", site.Design, err)
	}

	// Social links: stored and read back in their own column
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA", FacebookURL: "f", InstagramURL: "i", YouTubeURL: "y", TikTokURL: "t"}); err != nil ||
		site.FacebookURL+site.InstagramURL+site.YouTubeURL+site.TikTokURL != "fiyt" {
		t.Fatalf("social = %+v, %v", site, err)
	}

	// Cover video: returns the one it replaces, and saving the site keeps it
	video := strings.Repeat("a", 32) + ".mp4"
	if previous, err := repo.SetSiteVideo(ctx, inst.ID, video, "Tester"); err != nil || previous != "" {
		t.Fatalf("previous = %q, %v", previous, err)
	}
	if site, err = repo.SaveSite(ctx, inst.ID, domain.InstitutionSite{DisplayName: "CEBA"}); err != nil || site.HeroVideo != video {
		t.Fatalf("video not kept: %q, %v", site.HeroVideo, err)
	}
	if previous, err := repo.SetSiteVideo(ctx, inst.ID, "", "Tester"); err != nil || previous != video {
		t.Fatalf("previous = %q, %v", previous, err)
	}

	// Structure: active levels in order with their grades; modes from the academic profile
	levels, modes, err := repo.PublicStructure(ctx, inst.ID)
	if err != nil || len(levels) != 0 || len(modes) != 0 {
		t.Fatalf("empty structure = %+v %v, %v", levels, modes, err)
	}
	err = academic.CreateStructure(ctx, inst.ID, []domain.Level{
		{Code: "avanzado", Name: "Ciclo Avanzado", Position: 1, Grades: []domain.Grade{{Code: "2", Name: "2.° grado", ShortName: "2.°", Position: 1}, {Code: "1", Name: "1.° grado", ShortName: "1.°", Position: 0}}},
		{Code: "inicial", Name: "Ciclo Inicial", Position: 0, Grades: []domain.Grade{{Code: "1", Name: "1.° grado", ShortName: "1.°", Position: 0}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO academic.settings (institution_id, term_scheme, grading_scale, attention_modes)
		SELECT id, 'bimester', 'literal', '{in_person,distance}' FROM iam.institutions WHERE slug = 'repo-site'`)
	levels, modes, err = repo.PublicStructure(ctx, inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 2 || levels[0].Name != "Ciclo Inicial" || levels[1].Grades[0] != "1.° grado" || len(levels[1].Grades) != 2 {
		t.Fatalf("levels = %+v", levels)
	}
	if len(modes) != 2 || modes[0] != "in_person" {
		t.Fatalf("modes = %v", modes)
	}
}
