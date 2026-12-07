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
	HeroImage string
	// HeroVideo is the optional cover video (MP4), stored and replaced like the image. Only the vivid style plays it
	HeroVideo       string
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
	// Social profiles, each on its own network's domain (SiteSocialHosts); an empty one shows no button
	FacebookURL  string
	InstagramURL string
	YouTubeURL   string
	TikTokURL    string
	HeroBadge    string
	HeroTitle    string
	HeroSubtitle string
	Highlights   []SiteHighlight
	// Sections of the home page below the cover; always set when read. Nil on save keeps the stored ones
	Sections *SiteSections
	// Design (style, order and variant of each block); always set when read. Only the platform superadmin changes it,
	// with the logo and the colors: for anyone else the stored ones stay
	Design        *SiteDesign
	UpdatedByName string
	// Zero when the institution has not saved its site yet
	UpdatedAt time.Time
}

// SiteHighlight is one of the (up to three) short facts under the cover title
type SiteHighlight struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// SiteSections are the blocks of the home page below the cover. Saved is false while the institution never saved
// them: lt-edu-app then shows the suggested texts of the institution's kind
type SiteSections struct {
	Saved bool `json:"-"`
	// Platform only shows in the vivid style. Empty in sites saved before it existed: lt-edu-app then suggests its texts
	Platform   SiteSection `json:"platform"`
	Benefits   SiteSection `json:"benefits"`
	Modalities SiteSection `json:"modalities"`
	Structure  SiteSection `json:"structure"`
	Enrollment SiteSection `json:"enrollment"`
	FAQ        SiteSection `json:"faq"`
	CTA        SiteSection `json:"cta"`
}

// SiteSection is one block of the home page: shown or hidden, its heading and its items. What an item's key, title
// and text mean depends on the block (see SiteSectionItem)
type SiteSection struct {
	Enabled bool `json:"enabled"`
	// Small label above the title; the title marks the words to highlight between *asterisks*
	Kicker   string            `json:"kicker"`
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Items    []SiteSectionItem `json:"items"`
}

// SiteSectionItem is an entry of a block:
//   - platform: key = sample screen (SitePlatformScreens), title and text of the card
//   - benefits: key = icon (SiteBenefitIcons), title and text of the card
//   - modalities: key = form of attention (in_person | blended | distance), text = how it works here
//   - enrollment: key = requirement | step, title (and for a step, its text)
//   - faq: title = question, text = answer
//
// structure and cta have no items
type SiteSectionItem struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// SiteDesign is how the public site looks: a general style, the order of the blocks (cta always closes the page)
// and the variant of each block. Empty values mean the defaults
type SiteDesign struct {
	Style    string            `json:"style"`
	Order    []string          `json:"order"`
	Variants map[string]string `json:"variants"`
}

// SiteStyles are the general styles of a public site; the first one is the default
var SiteStyles = []string{"modern", "institutional", "minimal", "vivid"}

// SiteOrderedBlocks are the blocks whose order the design sets, in their default order
var SiteOrderedBlocks = []string{"platform", "benefits", "modalities", "structure", "enrollment", "faq"}

// SiteVariants are the layouts of each block; the first one is the default
var SiteVariants = map[string][]string{
	"benefits":   {"mosaic", "grid"},
	"modalities": {"cards", "list"},
	"structure":  {"timeline", "cards"},
	"enrollment": {"timeline", "cards"},
	"faq":        {"split", "simple"},
	"cta":        {"gradient", "simple"},
}

// SiteSocialHosts are the domains (and their subdomains) each social link may point to, by the field's name
var SiteSocialHosts = map[string][]string{
	"facebookUrl":  {"facebook.com", "fb.com", "fb.me"},
	"instagramUrl": {"instagram.com"},
	"youtubeUrl":   {"youtube.com", "youtu.be"},
	"tiktokUrl":    {"tiktok.com"},
}

// SitePlatformScreens are the sample screens the platform block may draw, one per card
var SitePlatformScreens = []string{"class", "assignments", "grades", "attendance"}

// SiteBenefitIcons are the icons a benefit card may use
var SiteBenefitIcons = []string{"award", "clock", "smartphone", "video", "users", "book", "shield", "graduation", "map", "heart", "star", "calendar"}

// PublicLevel is a level of the institution's structure as its home page lists it (EBA cycle, EBR level, CEPRE area,
// IEST program) with the names of its grades
type PublicLevel struct {
	Name        string
	Description string
	Grades      []string
}

// MaxSiteHighlights is how many highlights the cover shows
const MaxSiteHighlights = 3

// MaxSiteHeroBytes is the largest cover accepted: a 1600–1920 px wide photo, compressed, stays well below it
const MaxSiteHeroBytes = 600 << 10

// MaxSiteVideoBytes is the largest cover video accepted: 10 to 15 silent seconds at 720p–1080p fit in it
const MaxSiteVideoBytes = 6 << 20

var (
	ErrSiteNotSaved  = newError(KindInvalid, "site_not_saved", "Guarda primero los datos del sitio web y luego sube la portada.")
	ErrSiteHeroType  = newError(KindInvalid, "site_hero_type", "La portada debe ser una imagen JPG, PNG o WebP.")
	ErrSiteHeroSize  = newError(KindInvalid, "site_hero_size", "La portada pesa más de 600 KB. Redúcela (por ejemplo a 1600 px de ancho) y vuelve a subirla.")
	ErrSiteVideoType = newError(KindInvalid, "site_video_type", "El video de portada debe ser un archivo MP4.")
	ErrSiteVideoSize = newError(KindInvalid, "site_video_size", "El video pesa más de 6 MB. Recórtalo a 10 o 15 segundos o comprímelo y vuelve a subirlo.")
)

var ErrSiteReadOnly = newError(KindForbidden, "site_read_only", "Solo dirección edita el sitio web y la marca de la institución.")
