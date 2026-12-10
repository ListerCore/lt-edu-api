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
	Design *SiteDesign
	// Hero is the optional content of the split cover; always set when read. Dirección edits it (it is content, not
	// design). Nil on save keeps the stored one
	Hero          *SiteHero
	UpdatedByName string
	// Zero when the institution has not saved its site yet
	UpdatedAt time.Time
}

// SiteHighlight is one of the (up to four) short facts of the cover; the full-screen cover shows the first three and
// the split one draws each as a card with its optional icon (SiteBenefitIcons)
type SiteHighlight struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	Icon  string `json:"icon,omitempty"`
}

// SiteHero is the optional content of the split cover. Every part may stay empty: the cover then builds itself from
// the cover texts, the highlights, the cover image and the logo
type SiteHero struct {
	Promo        SiteHeroPromo        `json:"promo"`
	PrimaryCTA   SiteHeroCTA          `json:"primaryCta"`
	Slides       []SiteHeroSlide      `json:"slides"`
	Layout       SiteHeroLayout       `json:"layout"`
	FeatureLine  SiteHeroLine         `json:"featureLine"`
	TrustLine    SiteHeroLine         `json:"trustLine"`
	SecondaryCTA SiteHeroSecondaryCTA `json:"secondaryCta"`
	Media        SiteHeroMediaConfig  `json:"media"`
}

// SiteHeroPromo is the promotional band; hidden while disabled
type SiteHeroPromo struct {
	Enabled   bool   `json:"enabled"`
	Label     string `json:"label"`
	OldValue  string `json:"oldValue"`
	Value     string `json:"value"`
	Note      string `json:"note"`
	Icon      string `json:"icon"`
	Tone      string `json:"tone"`
	NoteStyle string `json:"noteStyle"`
}

// SiteHeroCTA is the main button; an empty label or href takes the default of the institution's kind
type SiteHeroCTA struct {
	Label string `json:"label"`
	Href  string `json:"href"`
	Icon  string `json:"icon"`
}

// SiteHeroSlide is an image, a direct https video, or a YouTube embed of the media panel
type SiteHeroSlide struct {
	Kind      string `json:"kind"`
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	PosterURL string `json:"posterUrl"`
	Caption   string `json:"caption"`
}

// SiteHeroLayout controls alignment, typography, title size and component visibility for the split cover
type SiteHeroLayout struct {
	Align          string   `json:"align"`
	TitleGradient  string   `json:"titleGradient"`
	HideBadge      bool     `json:"hideBadge"`
	HideSubtitle   bool     `json:"hideSubtitle"`
	HideHighlights bool     `json:"hideHighlights"`
	HighlightStyle string   `json:"highlightStyle"`
	HidePrimaryCTA bool     `json:"hidePrimaryCta"`
	TitleSize      string   `json:"titleSize"`
	SubtitleSize   string   `json:"subtitleSize"`
	FontStyle      string   `json:"fontStyle"`
	CTASize        string   `json:"ctaSize"`
	MediaPosition  string   `json:"mediaPosition"`
	FrameStyle     string   `json:"frameStyle"`
	SectionSize    string   `json:"sectionSize"`
	MediaSize      string   `json:"mediaSize"`
	ContentOrder   []string `json:"contentOrder"`
	MediaAlign     string   `json:"mediaAlign"`
}

// SiteHeroLine is a structured value or authorization line with an optional icon
type SiteHeroLine struct {
	Enabled bool   `json:"enabled"`
	Icon    string `json:"icon"`
	Text    string `json:"text"`
}

// SiteHeroSecondaryCTA is the editable WhatsApp or secondary action pill
type SiteHeroSecondaryCTA struct {
	Hide  bool   `json:"hide"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Href  string `json:"href"`
	Icon  string `json:"icon"`
	Style string `json:"style"`
}

// SiteHeroMediaConfig configures player controls and overlays on the media panel
type SiteHeroMediaConfig struct {
	ControlsMode    string `json:"controlsMode"`
	LogoPosition    string `json:"logoPosition"`
	HideCounter     bool   `json:"hideCounter"`
	HideCenterPlay  bool   `json:"hideCenterPlay"`
	DisableAutoplay bool   `json:"disableAutoplay"`
	Radius          string `json:"radius"`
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
	// Optional https image below the heading
	ImageURL string `json:"imageUrl,omitempty"`
}

// SiteSectionItem is an entry of a block:
//   - platform: key = sample screen (SitePlatformScreens), title and text of the card
//   - benefits: key = icon (SiteBenefitIcons), title and text of the card
//   - modalities: key = form of attention (in_person | blended | distance), text = how it works here
//   - structure: optional hierarchical academic architecture items (SiteStructureItemKeys)
//   - enrollment: key = requirement | step, title (and for a step, its text)
//   - faq: title = question, text = answer
//
// cta has no items
type SiteSectionItem struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Text  string `json:"text"`
	// Optional https image of the card (platform, benefits, modalities and enrollment steps)
	ImageURL string `json:"imageUrl,omitempty"`
}

// SiteDesign is how the public site looks: a general style, the order of the blocks (cta always closes the page)
// and the variant of each block. Empty values mean the defaults
type SiteDesign struct {
	Style           string              `json:"style"`
	Order           []string            `json:"order"`
	Variants        map[string]string   `json:"variants"`
	AnnouncementBar SiteAnnouncementBar `json:"announcementBar"`
	SectionRadius   string              `json:"sectionRadius"`
	// Visual editor of each block (SiteSectionStyle). Absent in sites saved before it: they render as they did
	SectionStyles map[string]SiteSectionStyle `json:"sectionStyles,omitempty"`
	// Look of the home pop-up (featured announcements). Absent in sites saved before it: the pop-up keeps its look
	Popup *SitePopupStyle `json:"popup,omitempty"`
	// Panel complexity (SiteCustomizationLevels); empty reads as advanced. Only the panel reads it
	CustomizationLevel string `json:"customizationLevel,omitempty"`
	// Global design tokens (site_design_tokens.go). Absent in sites saved before them: they render as they did
	Tokens *SiteDesignTokens `json:"tokens,omitempty"`
	// Public "Nosotros" page (site_about.go). Absent in sites saved before it: the page does not exist
	About *SiteAboutPage `json:"about,omitempty"`
	// Header menu order/visibility and button colors (site_about.go). Absent: the header looks as before
	Header *SiteHeaderStyle `json:"header,omitempty"`
	// Defaults of the $$gradient$$ marks (site_about.go). Absent: gold letters, as before
	GradientMarks *SiteGradientMarks `json:"gradientMarks,omitempty"`
}

// SitePopupStyle is how the home pop-up looks: a layout template, the window's corners and border, and what happens
// to the page behind it. The content always comes from the public announcements within their validity window
type SitePopupStyle struct {
	Variant            string `json:"variant"`
	BorderRadius       int    `json:"borderRadius"`
	BorderWidth        string `json:"borderWidth"`
	BorderStyle        string `json:"borderStyle"`
	BorderColor        string `json:"borderColor"`
	BackdropMode       string `json:"backdropMode"`
	BackdropBlurAmount int    `json:"backdropBlurAmount"`
	BackdropTintColor  string `json:"backdropTintColor"`
	BackdropOpacity    int    `json:"backdropOpacity"`
}

// Catalogs and limits of the home pop-up. The first value of each catalog fills an empty field; the app sends every
// field, and its defaults reproduce the look the pop-up had before it was configurable (rounded 12 px, thin border,
// light blur with a 10 % black tint)
var (
	SitePopupVariants      = []string{"auto", "info", "flyer", "split", "urgent", "promo"}
	SitePopupBorderWidths  = []string{"thin", "none", "medium", "thick"}
	SitePopupBorderStyles  = []string{"solid", "dashed", "double"}
	SitePopupBackdropModes = []string{"blur_dim", "none", "dim", "blur"}
)

const (
	MaxSitePopupRadius  = 40
	MaxSitePopupBlur    = 24
	MaxSitePopupOpacity = 90
)

// SiteAnnouncementBar is Module 1 of the web configuration engine: prioritized, at-most-one announcement bars
type SiteAnnouncementBar struct {
	Enabled bool                   `json:"enabled"`
	Items   []SiteAnnouncementItem `json:"items"`
}

type SiteAnnouncementItem struct {
	ID               string                   `json:"id"`
	Kind             string                   `json:"kind"`
	Source           string                   `json:"source"`
	Badge            string                   `json:"badge"`
	Icon             string                   `json:"icon"`
	Text             string                   `json:"text"`
	MobileText       string                   `json:"mobileText"`
	CTA              SiteAnnouncementCTA      `json:"cta"`
	CouponCode       string                   `json:"couponCode"`
	ExpiredText      string                   `json:"expiredText"`
	Progress         SiteAnnouncementProgress `json:"progress"`
	Slides           []SiteAnnouncementSlide  `json:"slides"`
	Surface          string                   `json:"surface"`
	SemanticTone     string                   `json:"semanticTone"`
	BgColor          string                   `json:"bgColor"`
	TextColor        string                   `json:"textColor"`
	Alignment        string                   `json:"alignment"`
	ThemeMode        string                   `json:"themeMode"`
	Position         string                   `json:"position"`
	ScrollBehavior   string                   `json:"scrollBehavior"`
	Dismissible      bool                     `json:"dismissible"`
	DismissDuration  string                   `json:"dismissDuration"`
	RotationSeconds  int                      `json:"rotationSeconds"`
	Status           string                   `json:"status"`
	Priority         int                      `json:"priority"`
	StartAt          string                   `json:"startAt"`
	EndAt            string                   `json:"endAt"`
	Timezone         string                   `json:"timezone"`
	IncludePaths     []string                 `json:"includePaths"`
	ExcludePaths     []string                 `json:"excludePaths"`
	Device           string                   `json:"device"`
	Audience         string                   `json:"audience"`
	UtmCampaign      string                   `json:"utmCampaign"`
	AllowOnProtected bool                     `json:"allowOnProtected"`
}

type SiteAnnouncementCTA struct {
	Label        string `json:"label"`
	Href         string `json:"href"`
	OpenInNewTab bool   `json:"openInNewTab"`
	Style        string `json:"style"`
}

type SiteAnnouncementProgress struct {
	Current int    `json:"current"`
	Target  int    `json:"target"`
	Unit    string `json:"unit"`
}

type SiteAnnouncementSlide struct {
	Source     string `json:"source"`
	Text       string `json:"text"`
	MobileText string `json:"mobileText"`
	CTALabel   string `json:"ctaLabel"`
	CTAHref    string `json:"ctaHref"`
}

const (
	MaxSiteAnnouncements       = 8
	MinSiteAnnouncementSlides  = 2
	MaxSiteAnnouncementSlides  = 4
	MaxSiteAnnouncementPaths   = 10
	DefaultAnnouncementTZ      = "America/Lima"
	DefaultAnnouncementRotateS = 5
)

var (
	SiteAnnouncementKinds            = []string{"static", "cta", "countdown", "coupon", "carousel", "marquee", "progress", "status", "floating_bottom"}
	SiteAnnouncementSources          = []string{"manual", "institution.identity", "academic.levels", "academic.attention_modes", "section.enrollment", "section.hero_promo", "contact.whatsapp", "news.latest"}
	SiteAnnouncementIcons            = []string{"megaphone", "sparkles", "bell", "clock", "tag", "info", "check", "alert", "flame", "calendar", "graduation", "shield"}
	SiteAnnouncementCTAStyles        = []string{"link", "pill", "outline"}
	SiteAnnouncementSurfaces         = []string{"brand", "solid", "gradient", "semantic"}
	SiteAnnouncementTones            = []string{"info", "success", "warning", "danger"}
	SiteAnnouncementAlignments       = []string{"center", "split"}
	SiteAnnouncementThemes           = []string{"adaptive", "high_contrast"}
	SiteAnnouncementPositions        = []string{"above_header", "below_header", "bottom"}
	SiteAnnouncementScrolls          = []string{"static", "sticky"}
	SiteAnnouncementDismissDurations = []string{"session", "24h", "7d", "permanent"}
	SiteAnnouncementStatuses         = []string{"active", "inactive", "scheduled"}
	SiteAnnouncementDevices          = []string{"all", "mobile", "desktop"}
	SiteAnnouncementAudiences        = []string{"all", "anonymous", "authenticated"}
)

// SiteStyles are the general styles of a public site; the first one is the default
var SiteStyles = []string{"modern", "institutional", "minimal", "vivid"}

// SiteSectionRadii are the optional section corner rounding overrides
var SiteSectionRadii = []string{"none", "sm", "md", "lg", "xl"}

// SiteOrderedBlocks are the blocks whose order the design sets, in their default order
var SiteOrderedBlocks = []string{"platform", "benefits", "modalities", "structure", "enrollment", "faq"}

// SiteVariants are the layouts of each block; the first one is the default
var SiteVariants = map[string][]string{
	"benefits":   {"mosaic", "grid"},
	"modalities": {"cards", "list"},
	"structure":  {"timeline", "cards", "architecture"},
	"enrollment": {"timeline", "cards"},
	"faq":        {"split", "simple"},
	"cta":        {"gradient", "simple"},
	// The cover: full screen over the photo, or split with the media panel on the side
	"hero": {"cover", "split_showcase"},
	// Public page & hero backdrop: blueprint grid (default), clean none, ambient glow, subtle dots, or diagonal mesh
	"background": {"grid", "none", "glow", "dots", "mesh"},
}

// SiteHeroCTAIcons are the icons the split cover's buttons may use
var SiteHeroCTAIcons = []string{"send", "log-in", "pen", "calendar", "phone", "graduation", "arrow-right", "sparkles", "message"}

// SiteHeroSlideKinds are the kinds of media of the split cover
var SiteHeroSlideKinds = []string{"image", "video", "youtube"}

var (
	SiteHeroAlignments      = []string{"left", "center"}
	SiteHeroTitleGradients  = []string{"asterisks", "full"}
	SiteHeroHighlightStyles = []string{"soft", "solid"}
	SiteHeroTitleSizes      = []string{"compact", "default", "large", "display"}
	SiteHeroSubtitleSizes   = []string{"sm", "md", "lg"}
	SiteHeroFontStyles      = []string{"modern", "editorial", "geometric", "humanist", "tech"}
	SiteHeroCTASizes        = []string{"sm", "md", "lg"}
	SiteHeroMediaPositions  = []string{"right", "left", "bottom", "top"}
	SiteHeroFrameStyles     = []string{"none", "subtle", "card", "media_only"}
	SiteHeroBlockSizes      = []string{"sm", "md", "lg"}
	SiteHeroContentBlocks   = []string{"badge", "title", "subtitle", "lines", "promo", "highlights", "ctas"}
	SiteHeroMediaAligns     = []string{"start", "title", "center", "end"}
	SiteHeroPromoIcons      = []string{"tag", "flame", "sparkles", "award", "percent", "clock"}
	SiteHeroPromoTones      = []string{"warm", "brand", "accent"}
	SiteHeroPromoNoteStyles = []string{"pill", "text"}
	SiteHeroSecondaryKinds  = []string{"whatsapp", "custom"}
	SiteHeroSecondaryStyles = []string{"whatsapp", "outline", "soft"}
	SiteHeroMediaControls   = []string{"dock", "overlay", "minimal"}
	SiteHeroLogoPositions   = []string{"top_right", "top_left", "none"}
	SiteHeroMediaRadii      = []string{"none", "sm", "md", "lg", "xl"}
)

// MaxSiteHeroSlides is how many images or videos the split cover's media panel takes
const MaxSiteHeroSlides = 3

// SiteBenefitIcons are the icons a benefit card or structured hero line may use
var SiteBenefitIcons = []string{"award", "clock", "smartphone", "video", "users", "book", "shield", "graduation", "map", "heart", "star", "calendar", "globe", "landmark", "laptop", "sparkles", "badge-check"}

// SiteSocialHosts are the domains (and their subdomains) each social link may point to, by the field's name
var SiteSocialHosts = map[string][]string{
	"facebookUrl":  {"facebook.com", "fb.com", "fb.me"},
	"instagramUrl": {"instagram.com"},
	"youtubeUrl":   {"youtube.com", "youtu.be"},
	"tiktokUrl":    {"tiktok.com"},
}

// SitePlatformScreens are the sample screens the platform block may draw, one per card
var SitePlatformScreens = []string{"class", "assignments", "grades", "attendance"}

// SiteStructureItemKeys are the item keys allowed when the structure block renders an academic architecture diagram
var SiteStructureItemKeys = []string{
	"root",
	"period",
	"curriculum_heading",
	"field_science",
	"field_humanities",
	"field_general",
	"unit_heading",
	"unit_box",
	"components_heading",
	"component_material",
	"component_book",
	"component_eval",
	"component_forum",
	"component_video",
	"component_live",
}

// PublicLevel is a level of the institution's structure as its home page lists it (EBA cycle, EBR level, CEPRE area,
// IEST program) with the names of its grades
type PublicLevel struct {
	Name        string
	Description string
	Grades      []string
}

// MaxSiteHighlights is how many highlights a site keeps (the full-screen cover shows the first three)
const MaxSiteHighlights = 4

// MaxSiteHeroBytes is the largest cover accepted: a 1600–1920 px wide photo, compressed, stays well below it
const MaxSiteHeroBytes = 600 << 10

// MaxSiteSectionImageBytes is the largest image of a home block or card: they show smaller than the cover
const MaxSiteSectionImageBytes = 400 << 10

// MaxSiteVideoBytes is the largest cover video accepted: 10 to 15 silent seconds at 720p–1080p fit in it
const MaxSiteVideoBytes = 6 << 20

var (
	ErrSiteNotSaved  = newError(KindInvalid, "site_not_saved", "Guarda primero los datos del sitio web y luego sube la portada.")
	ErrSiteHeroType  = newError(KindInvalid, "site_hero_type", "La portada debe ser una imagen JPG, PNG o WebP.")
	ErrSiteHeroSize  = newError(KindInvalid, "site_hero_size", "La portada pesa más de 600 KB. Redúcela (por ejemplo a 1600 px de ancho) y vuelve a subirla.")
	ErrSiteImageType = newError(KindInvalid, "site_image_type", "La imagen debe ser JPG, PNG o WebP.")
	ErrSiteImageSize = newError(KindInvalid, "site_image_size", "La imagen pesa más de 400 KB. Redúcela (por ejemplo a 1200 px de ancho) y vuelve a subirla.")
	ErrSiteVideoType = newError(KindInvalid, "site_video_type", "El video de portada debe ser un archivo MP4.")
	ErrSiteVideoSize = newError(KindInvalid, "site_video_size", "El video pesa más de 6 MB. Recórtalo a 10 o 15 segundos o comprímelo y vuelve a subirlo.")
)

var ErrSiteReadOnly = newError(KindForbidden, "site_read_only", "Solo dirección edita el sitio web y la marca de la institución.")
