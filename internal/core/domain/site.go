package domain

import "time"

// InstitutionSite is the public site and brand of an institution (iam.institution_sites). Every empty field means
// "keep the platform's own value": an institution that never saved one looks like the platform itself
type InstitutionSite struct {
	DisplayName string
	Tagline     string
	Description string
	LogoURL     string
	// HeroImage is the file name of the cover in object storage (sites/<institution_id>/<name>), empty without one.
	// It changes on every upload, and only the cover endpoints set it (saving the site keeps it)
	HeroImage       string
	PrimaryColor    string
	AccentColor     string
	Phone           string
	WhatsAppNumber  string
	WhatsAppMessage string
	EmailInfo       string
	EmailSupport    string
	EmailPrivacy    string
	Address         string
	City            string
	MapsURL         string
	HeroBadge       string
	HeroTitle       string
	HeroSubtitle    string
	Highlights      []SiteHighlight
	UpdatedByName   string
	// Zero when the institution has not saved its site yet
	UpdatedAt time.Time
}

// SiteHighlight is one of the (up to three) short facts under the cover title
type SiteHighlight struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// MaxSiteHighlights is how many highlights the cover shows
const MaxSiteHighlights = 3

// MaxSiteHeroBytes is the largest cover accepted: a 1600–1920 px wide photo, compressed, stays well below it
const MaxSiteHeroBytes = 600 << 10

var (
	ErrSiteNotSaved = newError(KindInvalid, "site_not_saved", "Guarda primero los datos del sitio web y luego sube la portada.")
	ErrSiteHeroType = newError(KindInvalid, "site_hero_type", "La portada debe ser una imagen JPG, PNG o WebP.")
	ErrSiteHeroSize = newError(KindInvalid, "site_hero_size", "La portada pesa más de 600 KB. Redúcela (por ejemplo a 1600 px de ancho) y vuelve a subirla.")
)

var ErrSiteReadOnly = newError(KindForbidden, "site_read_only", "Solo dirección edita el sitio web y la marca de la institución.")
