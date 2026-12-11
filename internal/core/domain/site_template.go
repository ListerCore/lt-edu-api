package domain

import "time"

// SiteTemplate is a site design the platform keeps to reuse in any institution (Configuración › Sitio web ›
// Plantillas): colors, cover texts and layout, sections, the "Nosotros" page, notices and look. Site carries no data
// of an institution (name, tagline, description, logo, contact, social profiles, uploaded cover or block images)
type SiteTemplate struct {
	ID            string
	Name          string
	Description   string
	Site          InstitutionSite
	UpdatedByName string
	UpdatedAt     time.Time
}

// SiteTemplateLimits are the lengths the panel and the table allow
var SiteTemplateLimits = struct{ Name, Description, Count int }{Name: 80, Description: 240, Count: 200}

// ErrSiteTemplateForbidden: templates belong to the platform, so only its superadmin reads and changes them
var ErrSiteTemplateForbidden = newError(KindForbidden, "site_template_forbidden", "Solo la plataforma gestiona las plantillas del sitio web.")
