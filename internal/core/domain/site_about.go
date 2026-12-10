package domain

// SiteAboutPage is the public "Nosotros" page (/about) of an institution: a cover and its blocks in the order they
// show. It lives in the design JSONB, so it needs no column of its own
type SiteAboutPage struct {
	Enabled    bool               `json:"enabled"`
	NavLabel   string             `json:"navLabel"`
	Badge      string             `json:"badge"`
	Title      string             `json:"title"`
	Subtitle   string             `json:"subtitle"`
	ImageURL   string             `json:"imageUrl"`
	Sections   []SiteAboutSection `json:"sections"`
	ShowSubnav bool               `json:"showSubnav"`
	// Cover extras: kicker line, stat chips, two buttons, round photos and the in-page bar's own buttons
	Kicker            string          `json:"kicker,omitempty"`
	Stats             []SiteAboutItem `json:"stats,omitempty"`
	CTALabel          string          `json:"ctaLabel,omitempty"`
	CTAHref           string          `json:"ctaHref,omitempty"`
	SecondaryCTALabel string          `json:"secondaryCtaLabel,omitempty"`
	SecondaryCTAHref  string          `json:"secondaryCtaHref,omitempty"`
	PeopleImages      []string        `json:"peopleImages,omitempty"`
	PeopleCaption     string          `json:"peopleCaption,omitempty"`
	SubnavActions     []SiteAboutItem `json:"subnavActions,omitempty"`
}

// SiteAboutSection is one block of the "Nosotros" page; each kind reads the fields it needs
type SiteAboutSection struct {
	Kind              string          `json:"kind"`
	Enabled           bool            `json:"enabled"`
	NavLabel          string          `json:"navLabel"`
	Eyebrow           string          `json:"eyebrow"`
	Title             string          `json:"title"`
	Subtitle          string          `json:"subtitle"`
	Body              string          `json:"body"`
	ImageURL          string          `json:"imageUrl"`
	Items             []SiteAboutItem `json:"items"`
	CTALabel          string          `json:"ctaLabel"`
	CTAHref           string          `json:"ctaHref"`
	SecondaryCTALabel string          `json:"secondaryCtaLabel"`
	SecondaryCTAHref  string          `json:"secondaryCtaHref"`
	// Richer layouts: highlighted sentence, check list, caption over the picture, side timeline, tone and featured card
	Lead         string                 `json:"lead,omitempty"`
	Bullets      []string               `json:"bullets,omitempty"`
	ImageCaption *SiteAboutImageCaption `json:"imageCaption,omitempty"`
	SideTitle    string                 `json:"sideTitle,omitempty"`
	SideItems    []SiteAboutItem        `json:"sideItems,omitempty"`
	Tone         string                 `json:"tone,omitempty"`
	Feature      *SiteAboutFeature      `json:"feature,omitempty"`
}

// SiteAboutImageCaption is the overlay of a block's picture and its optional round seal
type SiteAboutImageCaption struct {
	Tag       string `json:"tag"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	Badge     string `json:"badge"`
	BadgeNote string `json:"badgeNote"`
}

// SiteAboutFeature is the text of a featured card next to the block's picture
type SiteAboutFeature struct {
	Eyebrow   string   `json:"eyebrow"`
	Title     string   `json:"title"`
	Text      string   `json:"text"`
	Bullets   []string `json:"bullets"`
	LinkLabel string   `json:"linkLabel"`
	LinkHref  string   `json:"linkHref"`
}

// SiteAboutItem is a card, row, picture or logo inside a block
type SiteAboutItem struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	Value    string `json:"value"`
	Icon     string `json:"icon"`
	ImageURL string `json:"imageUrl"`
	Href     string `json:"href"`
	Tag      string `json:"tag"`
}

// SiteHeaderStyle is the public header: the order and visibility of its menu links and the colors of the buttons
type SiteHeaderStyle struct {
	NavOrder      []string `json:"navOrder"`
	NavHidden     []string `json:"navHidden"`
	ButtonBg      string   `json:"buttonBg"`
	ButtonText    string   `json:"buttonText"`
	SecondaryBg   string   `json:"secondaryBg"`
	SecondaryText string   `json:"secondaryText"`
}

// SiteGradientMarks is the site-wide look of the $$gradient$$ marks: the palette, shape and direction a mark takes when
// it names none, and the stops of the institution's own palette ("propio")
type SiteGradientMarks struct {
	Palette    string `json:"palette"`
	Shape      string `json:"shape"`
	Direction  string `json:"direction"`
	CustomFrom string `json:"customFrom"`
	CustomVia  string `json:"customVia"`
	CustomTo   string `json:"customTo"`
}

// Closed catalogs of the gradient marks (the app's lib/gradient-text.ts has the same ones)
var (
	SiteGradientPalettes   = []string{"oro", "plata", "bronce", "fuego", "oceano", "aurora", "marca", "propio"}
	SiteGradientShapes     = []string{"texto", "caja", "pildora", "rombo", "marco", "subrayado"}
	SiteGradientDirections = []string{"horizontal", "vertical", "desc", "asc", "radial"}
)

// Kinds of blocks of the "Nosotros" page and the menu links the header may order
var (
	SiteAboutKinds   = []string{"intro", "advantages", "registry", "mission", "gallery", "modalities", "schedule", "partners", "cta"}
	SiteHeaderNavKey = []string{"modalities", "structure", "enrollment", "faq", "about", "news", "contact"}
	SiteAboutTones   = []string{"light", "alt", "dark"}
	SiteAboutActions = []string{"primary", "secondary", "gold"}
)

// Limits of the "Nosotros" page (the app keeps the same ones)
const (
	MaxSiteAboutSections = 16
	MaxSiteAboutItems    = 24
	MaxSiteAboutBullets  = 12
	MaxSiteAboutStats    = 6
	MaxSiteAboutPeople   = 6
	MaxSiteAboutActions  = 3
)
