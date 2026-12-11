package postgres

import (
	"context"
	"encoding/json"

	"api/internal/core/domain"
)

// siteTemplateContent is how a template's site is stored in iam.site_templates.content: only the design parts, under
// the same JSON shapes as iam.institution_sites (sections, design, hero)
type siteTemplateContent struct {
	PrimaryColor string                 `json:"primaryColor"`
	AccentColor  string                 `json:"accentColor"`
	HeroBadge    string                 `json:"heroBadge"`
	HeroTitle    string                 `json:"heroTitle"`
	HeroSubtitle string                 `json:"heroSubtitle"`
	Highlights   []domain.SiteHighlight `json:"highlights"`
	Sections     *domain.SiteSections   `json:"sections"`
	Design       *domain.SiteDesign     `json:"design"`
	Hero         *domain.SiteHero       `json:"hero"`
}

// encodeSiteTemplate keeps the design of the site as JSON for the content column
func encodeSiteTemplate(s domain.InstitutionSite) ([]byte, error) {
	return json.Marshal(siteTemplateContent{PrimaryColor: s.PrimaryColor, AccentColor: s.AccentColor, HeroBadge: s.HeroBadge, HeroTitle: s.HeroTitle,
		HeroSubtitle: s.HeroSubtitle, Highlights: s.Highlights, Sections: s.Sections, Design: s.Design, Hero: s.Hero})
}

// decodeSiteTemplate reads the content column back; an unreadable part becomes empty, as Site does with a stored site.
// Sections are marked saved, so the panel takes them as they are instead of suggesting its own texts
func decodeSiteTemplate(raw []byte) domain.InstitutionSite {
	var c siteTemplateContent
	_ = json.Unmarshal(raw, &c)
	out := domain.InstitutionSite{PrimaryColor: c.PrimaryColor, AccentColor: c.AccentColor, HeroBadge: c.HeroBadge, HeroTitle: c.HeroTitle,
		HeroSubtitle: c.HeroSubtitle, Highlights: c.Highlights, Sections: c.Sections, Design: c.Design, Hero: c.Hero}
	if out.Highlights == nil {
		out.Highlights = []domain.SiteHighlight{}
	}
	if out.Sections == nil {
		out.Sections = &domain.SiteSections{}
	}
	out.Sections.Saved = true
	if out.Design == nil {
		out.Design = &domain.SiteDesign{}
	}
	if out.Hero == nil {
		out.Hero = &domain.SiteHero{}
	}
	if out.Hero.Slides == nil {
		out.Hero.Slides = []domain.SiteHeroSlide{}
	}
	return out
}

// SiteTemplates lists the platform's own site templates, most recently changed first
func (r *InstitutionRepository) SiteTemplates(ctx context.Context, limit int) ([]domain.SiteTemplate, error) {
	rows, err := r.c.pool.Query(ctx, `SELECT id, name, description, content, updated_by_name, updated_at
		FROM iam.site_templates ORDER BY updated_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, academicErr(err)
	}
	defer rows.Close()
	out := []domain.SiteTemplate{}
	for rows.Next() {
		var t domain.SiteTemplate
		var content []byte
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &content, &t.UpdatedByName, &t.UpdatedAt); err != nil {
			return nil, academicErr(err)
		}
		t.Site = decodeSiteTemplate(content)
		out = append(out, t)
	}
	return out, academicErr(rows.Err())
}

// SaveSiteTemplate inserts a template (empty ID) or rewrites one; a missing ID gives domain.ErrNotFound
func (r *InstitutionRepository) SaveSiteTemplate(ctx context.Context, t domain.SiteTemplate) (domain.SiteTemplate, error) {
	content, err := encodeSiteTemplate(t.Site)
	if err != nil {
		return domain.SiteTemplate{}, err
	}
	var raw []byte
	out := domain.SiteTemplate{}
	if t.ID == "" {
		err = r.c.pool.QueryRow(ctx, `INSERT INTO iam.site_templates (name, description, content, created_by_name, updated_by_name)
			VALUES ($1, $2, $3::jsonb, $4, $4) RETURNING id, name, description, content, updated_by_name, updated_at`,
			t.Name, t.Description, string(content), t.UpdatedByName).
			Scan(&out.ID, &out.Name, &out.Description, &raw, &out.UpdatedByName, &out.UpdatedAt)
	} else {
		err = r.c.pool.QueryRow(ctx, `UPDATE iam.site_templates SET name = $2, description = $3, content = $4::jsonb, updated_by_name = $5
			WHERE id = $1 RETURNING id, name, description, content, updated_by_name, updated_at`,
			t.ID, t.Name, t.Description, string(content), t.UpdatedByName).
			Scan(&out.ID, &out.Name, &out.Description, &raw, &out.UpdatedByName, &out.UpdatedAt)
	}
	if err != nil {
		return domain.SiteTemplate{}, academicErr(err)
	}
	out.Site = decodeSiteTemplate(raw)
	return out, nil
}

// DeleteSiteTemplate removes a template; domain.ErrNotFound when there is none with that ID
func (r *InstitutionRepository) DeleteSiteTemplate(ctx context.Context, id string) error {
	tag, err := r.c.pool.Exec(ctx, `DELETE FROM iam.site_templates WHERE id = $1`, id)
	if err != nil {
		return academicErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
