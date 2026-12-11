package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"api/internal/core/domain"
)

// Own site templates (Configuración › Sitio web › Plantillas): the platform superadmin saves the design of the site
// being edited under a name and applies it later to any institution. They are global (not scoped to an institution),
// so the slug only resolves the session; applying one is done by the panel, which fills the form and lets Guardar
// publish it as usual

// SiteTemplates lists the saved templates, most recently changed first
func (s *InstitutionService) SiteTemplates(ctx context.Context, token, slug string) ([]domain.SiteTemplate, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return nil, err
	}
	if !sc.superadmin {
		return nil, domain.ErrSiteTemplateForbidden
	}
	return s.repo.SiteTemplates(ctx, domain.SiteTemplateLimits.Count)
}

// SaveSiteTemplate creates (empty ID) or rewrites a template. The site is cleaned of everything that belongs to one
// institution before it is checked with the same rules as a real save, so applying it later never fails validation
func (s *InstitutionService) SaveSiteTemplate(ctx context.Context, token, slug string, in domain.SiteTemplate) (domain.SiteTemplate, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return domain.SiteTemplate{}, err
	}
	if !sc.superadmin {
		return domain.SiteTemplate{}, domain.ErrSiteTemplateForbidden
	}
	in.Name, in.Description = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description)
	fields := map[string]string{}
	switch {
	case in.Name == "":
		fields["name"] = "Escribe un nombre para la plantilla."
	case utf8.RuneCountInString(in.Name) > domain.SiteTemplateLimits.Name:
		fields["name"] = "El nombre admite hasta 80 caracteres."
	}
	if utf8.RuneCountInString(in.Description) > domain.SiteTemplateLimits.Description {
		fields["description"] = "La descripción admite hasta 240 caracteres."
	}
	if len(fields) > 0 {
		return domain.SiteTemplate{}, domain.Validation(fields)
	}
	in.Site = templateSiteOf(in.Site)
	if siteFields := validateSite(&in.Site); len(siteFields) > 0 {
		return domain.SiteTemplate{}, domain.Validation(siteFields)
	}
	in.UpdatedByName = sc.userName
	out, err := s.repo.SaveSiteTemplate(ctx, in)
	if err != nil {
		return domain.SiteTemplate{}, err
	}
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site_template", EntityID: out.ID,
		Summary: "Guardó la plantilla de sitio web «" + out.Name + "»"})
	return out, nil
}

// DeleteSiteTemplate removes a template; sites that used it keep their design (applying copies it)
func (s *InstitutionService) DeleteSiteTemplate(ctx context.Context, token, slug, id string) error {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return err
	}
	if !sc.superadmin {
		return domain.ErrSiteTemplateForbidden
	}
	if err := s.repo.DeleteSiteTemplate(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditDelete, Entity: "site_template", EntityID: id,
		Summary: "Eliminó una plantilla de sitio web"})
	return nil
}

// templateSiteOf keeps only the design of a site: the institution's identity, contact, social profiles and uploaded
// cover are blanked, and uploaded block images (stored under one institution's folder and removed when it stops
// using them) are dropped, while https images stay. Nil parts become empty so the stored JSON is always complete
func templateSiteOf(in domain.InstitutionSite) domain.InstitutionSite {
	out := domain.InstitutionSite{
		PrimaryColor: in.PrimaryColor, AccentColor: in.AccentColor,
		HeroBadge: in.HeroBadge, HeroTitle: in.HeroTitle, HeroSubtitle: in.HeroSubtitle,
		Highlights: in.Highlights, Sections: in.Sections, Design: in.Design, Hero: in.Hero,
	}
	if out.Highlights == nil {
		out.Highlights = []domain.SiteHighlight{}
	}
	if out.Sections == nil {
		out.Sections = &domain.SiteSections{}
	} else {
		sections := *out.Sections
		for _, sec := range []*domain.SiteSection{&sections.Platform, &sections.Benefits, &sections.Modalities, &sections.Structure, &sections.Enrollment, &sections.FAQ, &sections.CTA} {
			if isSiteMediaName(sec.ImageURL) {
				sec.ImageURL = ""
			}
			items := make([]domain.SiteSectionItem, len(sec.Items))
			copy(items, sec.Items)
			for i := range items {
				if isSiteMediaName(items[i].ImageURL) {
					items[i].ImageURL = ""
				}
			}
			sec.Items = items
		}
		out.Sections = &sections
	}
	if out.Design == nil {
		out.Design = &domain.SiteDesign{}
	} else if out.Design.About != nil {
		// The "Nosotros" page takes uploaded images too (cover, round photos, blocks and their cards): drop them as
		// well, on copies, so the site the template came from keeps its own
		design := *out.Design
		about := templateAboutOf(*out.Design.About)
		design.About = &about
		out.Design = &design
	}
	if out.Hero == nil {
		out.Hero = &domain.SiteHero{Slides: []domain.SiteHeroSlide{}}
	}
	return out
}

// templateAboutOf is a copy of the "Nosotros" page without uploaded images; https ones stay
func templateAboutOf(a domain.SiteAboutPage) domain.SiteAboutPage {
	keep := func(v string) string {
		if isSiteMediaName(strings.TrimSpace(v)) {
			return ""
		}
		return v
	}
	items := func(in []domain.SiteAboutItem) []domain.SiteAboutItem {
		if in == nil {
			return nil
		}
		out := make([]domain.SiteAboutItem, len(in))
		copy(out, in)
		for i := range out {
			out[i].ImageURL = keep(out[i].ImageURL)
		}
		return out
	}
	a.ImageURL = keep(a.ImageURL)
	a.Stats = items(a.Stats)
	a.SubnavActions = items(a.SubnavActions)
	if a.PeopleImages != nil {
		people := make([]string, 0, len(a.PeopleImages))
		for _, p := range a.PeopleImages {
			if p = keep(p); p != "" {
				people = append(people, p)
			}
		}
		a.PeopleImages = people
	}
	if a.Sections != nil {
		sections := make([]domain.SiteAboutSection, len(a.Sections))
		copy(sections, a.Sections)
		for i := range sections {
			sections[i].ImageURL = keep(sections[i].ImageURL)
			sections[i].Items = items(sections[i].Items)
			sections[i].SideItems = items(sections[i].SideItems)
		}
		a.Sections = sections
	}
	return a
}
