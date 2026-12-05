package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"

	"api/internal/core/domain"
)

// The cover image of an institution's public site is uploaded from Configuración › Sitio web and kept in the
// platform's object storage under sites/<institution_id>/<32 hex>.<ext>. Every upload gets a new name, so the
// public URL changes with it and browsers may cache it for good; the previous file is removed

var siteHeroTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

var siteHeroNamePattern = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|webp)$`)

func siteHeroKey(institutionID, name string) string { return "sites/" + institutionID + "/" + name }

// SiteHeroFile is the cover as the public endpoint streams it
type SiteHeroFile struct {
	Body        io.ReadCloser
	Size        int64
	ContentType string
}

// UploadSiteHero stores a new cover (JPG, PNG or WebP up to domain.MaxSiteHeroBytes, recognized by its bytes, not
// by the name it came with) and returns its file name. Only dirección and the platform superadmin may, and the
// site must be saved first
func (s *InstitutionService) UploadSiteHero(ctx context.Context, token, slug string, body io.Reader) (string, error) {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return "", err
	}
	if !membersManagers[sc.role] {
		return "", domain.ErrSiteReadOnly
	}
	if s.store == nil || !s.store.Ready() {
		return "", domain.ErrStorageUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(body, domain.MaxSiteHeroBytes+1))
	if err != nil {
		return "", domain.ErrStorageUnavailable
	}
	if len(data) > domain.MaxSiteHeroBytes {
		return "", domain.ErrSiteHeroSize
	}
	contentType := http.DetectContentType(data)
	ext, ok := siteHeroTypes[contentType]
	if !ok || len(data) == 0 {
		return "", domain.ErrSiteHeroType
	}
	name := randomHex(16) + ext
	key := siteHeroKey(sc.institution.ID, name)
	if err := s.store.Put(ctx, key, contentType, bytes.NewReader(data), int64(len(data))); err != nil {
		return "", domain.ErrStorageUnavailable
	}
	previous, err := s.repo.SetSiteHero(ctx, sc.institution.ID, name, sc.userName)
	if err != nil {
		_ = s.store.Delete(context.WithoutCancel(ctx), key)
		return "", err
	}
	s.dropSiteHero(ctx, sc.institution.ID, previous)
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Cambió la imagen de portada del sitio web"})
	s.changed(ctx, sc, "site")
	return name, nil
}

// RemoveSiteHero takes the cover away: the home falls back to the brand colors and the logo
func (s *InstitutionService) RemoveSiteHero(ctx context.Context, token, slug string) error {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return err
	}
	if !membersManagers[sc.role] {
		return domain.ErrSiteReadOnly
	}
	previous, err := s.repo.SetSiteHero(ctx, sc.institution.ID, "", sc.userName)
	if err != nil {
		return err
	}
	if previous == "" {
		return nil
	}
	s.dropSiteHero(ctx, sc.institution.ID, previous)
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Quitó la imagen de portada del sitio web"})
	s.changed(ctx, sc, "site")
	return nil
}

// OpenSiteHero streams the current cover of an institution, without a session (it is on its public home). Any
// other name, an old one included, is not found
func (s *InstitutionService) OpenSiteHero(ctx context.Context, slug, name string) (SiteHeroFile, error) {
	if !siteHeroNamePattern.MatchString(name) || s.store == nil || !s.store.Ready() {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	inst, site, err := s.PublicSite(ctx, slug)
	if err != nil {
		return SiteHeroFile{}, err
	}
	if site.HeroImage != name {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	body, size, err := s.store.Get(ctx, siteHeroKey(inst.ID, name))
	if err != nil {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	contentType := "image/jpeg"
	for t, ext := range siteHeroTypes {
		if strings.HasSuffix(name, ext) {
			contentType = t
		}
	}
	return SiteHeroFile{Body: body, Size: size, ContentType: contentType}, nil
}

// dropSiteHero removes a replaced cover; a failure only leaves an orphan file behind, never a broken site
func (s *InstitutionService) dropSiteHero(ctx context.Context, institutionID, name string) {
	if name == "" || s.store == nil || !siteHeroNamePattern.MatchString(name) {
		return
	}
	_ = s.store.Delete(context.WithoutCancel(ctx), siteHeroKey(institutionID, name))
}
