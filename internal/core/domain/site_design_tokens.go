package domain

// Extended Design System of the public site (design.tokens) and the complexity level of the panel
// (design.customizationLevel). Every value is a #rrggbb color or a choice of a closed catalog: lt-edu-app maps each one
// to fixed CSS, so no free CSS ever reaches a page. Empty means "follow the style" and is never stored

// SiteDesignTokens groups the global tokens; a nil group sets nothing
type SiteDesignTokens struct {
	Colors     *SiteColorTokens      `json:"colors,omitempty"`
	Typography *SiteTypographyTokens `json:"typography,omitempty"`
	Spacing    *SiteSpacingTokens    `json:"spacing,omitempty"`
	Surface    *SiteSurfaceTokens    `json:"surface,omitempty"`
}

// SiteColorTokens is the extended semantic palette (7.1)
type SiteColorTokens struct {
	Secondary     string `json:"secondary,omitempty"`
	Background    string `json:"background,omitempty"`
	Surface       string `json:"surface,omitempty"`
	TextPrimary   string `json:"textPrimary,omitempty"`
	TextSecondary string `json:"textSecondary,omitempty"`
	Border        string `json:"border,omitempty"`
	Success       string `json:"success,omitempty"`
	Warning       string `json:"warning,omitempty"`
	Error         string `json:"error,omitempty"`
	HeroText      string `json:"heroText,omitempty"`
}

// SiteTypographyTokens is the type system (7.2)
type SiteTypographyTokens struct {
	FontFamily    string `json:"fontFamily,omitempty"`
	HeadingScale  string `json:"headingScale,omitempty"`
	BodyScale     string `json:"bodyScale,omitempty"`
	HeadingWeight string `json:"headingWeight,omitempty"`
	LineHeight    string `json:"lineHeight,omitempty"`
	LetterSpacing string `json:"letterSpacing,omitempty"`
	TextAlign     string `json:"textAlign,omitempty"`
}

// SiteSpacingTokens is the spacing scale (7.3)
type SiteSpacingTokens struct {
	PaddingScale     string `json:"paddingScale,omitempty"`
	MarginScale      string `json:"marginScale,omitempty"`
	GapScale         string `json:"gapScale,omitempty"`
	SectionSpacing   string `json:"sectionSpacing,omitempty"`
	ContainerWidth   string `json:"containerWidth,omitempty"`
	ContainerPadding string `json:"containerPadding,omitempty"`
}

// SiteSurfaceTokens is surface, grids and motion (7.4); the corner rounding token is SiteDesign.SectionRadius
type SiteSurfaceTokens struct {
	Shadow            string `json:"shadow,omitempty"`
	GridDensity       string `json:"gridDensity,omitempty"`
	ZIndexStrategy    string `json:"zIndexStrategy,omitempty"`
	TransitionStyle   string `json:"transitionStyle,omitempty"`
	AnimationDuration string `json:"animationDuration,omitempty"`
}

// SiteCustomizationLevels are the complexity levels of the panel: 1 basic, 2 intermediate, 3 advanced
var SiteCustomizationLevels = []string{"basic", "intermediate", "advanced"}

// SiteTokenOptions are the closed values of each token choice, by catalog name
var SiteTokenOptions = map[string][]string{
	"fontFamily":        SiteHeroFontStyles,
	"headingScale":      {"compact", "default", "large", "display"},
	"bodyScale":         {"sm", "md", "lg"},
	"headingWeight":     {"medium", "semibold", "bold", "extrabold"},
	"lineHeight":        {"tight", "normal", "relaxed"},
	"letterSpacing":     {"tight", "normal", "wide"},
	"textAlign":         {"left", "center"},
	"scale3":            {"compact", "normal", "relaxed"},
	"sectionSpacing":    {"compact", "normal", "relaxed", "spacious"},
	"containerWidth":    {"narrow", "default", "wide", "full"},
	"shadow":            {"none", "soft", "medium", "strong"},
	"gridDensity":       {"standard", "compact", "wide"},
	"zIndexStrategy":    {"default", "elevated"},
	"transitionStyle":   {"none", "subtle", "smooth", "snappy"},
	"animationDuration": {"instant", "fast", "normal", "slow"},
}
