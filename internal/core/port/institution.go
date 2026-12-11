package port

import (
	"context"
	"time"

	"api/internal/core/domain"
)

// InstitutionRepository is the institution file in PostgreSQL (academic.authorizations, academic.platform_sheets).
// Lookups that find nothing return domain.ErrNotFound
type InstitutionRepository interface {
	InstitutionBySlug(ctx context.Context, slug string) (domain.Institution, error)
	// Authorizations lists the institution's resolutions, newest first, with their attachment counts
	Authorizations(ctx context.Context, institutionID string) ([]domain.Authorization, error)
	Authorization(ctx context.Context, institutionID, id string) (domain.Authorization, error)
	// SaveAuthorization inserts (empty ID) or rewrites one; a level of another institution behaves as missing
	SaveAuthorization(ctx context.Context, a domain.Authorization) (domain.Authorization, error)
	// DeleteAuthorization removes the record (the service refuses while it has files)
	DeleteAuthorization(ctx context.Context, institutionID, id string) error
	// PlatformSheet returns the sheet, or an empty one when the institution has none yet
	PlatformSheet(ctx context.Context, institutionID string) (domain.PlatformSheet, error)
	SavePlatformSheet(ctx context.Context, institutionID string, p domain.PlatformSheet) (domain.PlatformSheet, error)
	// AuthorizedModes maps each level id to the forms of attention authorized for it on day; the "" key holds the
	// forms authorized for every cycle. ok=false when the institution has no attention_mode authorization at all
	AuthorizedModes(ctx context.Context, institutionID string, day time.Time) (modes map[string][]string, ok bool, err error)

	// DisabledModules lists the optional modules the institution turned off
	DisabledModules(ctx context.Context, institutionID string) ([]string, error)
	// SetModuleDisabled turns one optional module off (disabled=true) or back on
	SetModuleDisabled(ctx context.Context, institutionID, module string, disabled bool, userID string) error

	// Site returns the public site and brand, or an empty one (zero UpdatedAt) when the institution has none yet
	Site(ctx context.Context, institutionID string) (domain.InstitutionSite, error)
	// SaveSite keeps the stored cover (HeroImage, HeroVideo); only SetSiteHero and SetSiteVideo change it
	SaveSite(ctx context.Context, institutionID string, s domain.InstitutionSite) (domain.InstitutionSite, error)
	// PublicStructure lists the active levels with their grades and the forms of attention, for the home page
	PublicStructure(ctx context.Context, institutionID string) ([]domain.PublicLevel, []string, error)
	// SetSiteHero replaces the cover's file name and returns the previous one; domain.ErrSiteNotSaved when the
	// institution has no site yet
	SetSiteHero(ctx context.Context, institutionID, image, byName string) (previous string, err error)
	// SetSiteVideo does the same with the cover video
	SetSiteVideo(ctx context.Context, institutionID, video, byName string) (previous string, err error)

	// SiteTemplates lists the platform's own site templates (iam.site_templates), most recently changed first
	SiteTemplates(ctx context.Context, limit int) ([]domain.SiteTemplate, error)
	// SaveSiteTemplate inserts (empty ID) or rewrites a template; domain.ErrNotFound when the ID does not exist
	SaveSiteTemplate(ctx context.Context, t domain.SiteTemplate) (domain.SiteTemplate, error)
	// DeleteSiteTemplate removes a template; domain.ErrNotFound when there is none
	DeleteSiteTemplate(ctx context.Context, id string) error

	// Members lists the accounts holding one of roles in the institution and the pending invitations to them
	Members(ctx context.Context, institutionID string, roles []string) ([]domain.Member, error)
	// GrantRole gives roleCode to the account with that email, or leaves an invitation when there is none yet;
	// pending=true in the latter case. domain.ErrMemberExists when the role or invitation is already there
	GrantRole(ctx context.Context, institutionID, email, roleCode, grantedBy string) (pending bool, err error)
	// Member reads one access (account role or pending invitation) of the institution
	Member(ctx context.Context, institutionID, id string) (domain.Member, error)
	// CountRole counts the accounts holding roleCode in the institution
	CountRole(ctx context.Context, institutionID, roleCode string) (int, error)
	// RevokeMember removes the role from the account, or revokes the pending invitation
	RevokeMember(ctx context.Context, institutionID, id string) error
}
