package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"regexp"

	"api/internal/core/domain"
)

// The cover video of an institution's public site lives next to its cover image (institution_site_hero.go) and follows
// the same rules: a new name on every upload, the previous file removed, served without a session

const siteVideoType = "video/mp4"

var siteVideoNamePattern = regexp.MustCompile(`^[0-9a-f]{32}\.mp4$`)

// UploadSiteVideo stores a new cover video (MP4 up to domain.MaxSiteVideoBytes, recognized by its bytes) and returns its
// file name. Only dirección and the platform superadmin may, and the site must be saved first
func (s *InstitutionService) UploadSiteVideo(ctx context.Context, token, slug string, body io.Reader) (string, error) {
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
	data, err := io.ReadAll(io.LimitReader(body, domain.MaxSiteVideoBytes+1))
	if err != nil {
		return "", domain.ErrStorageUnavailable
	}
	if err := checkSiteVideo(data); err != nil {
		return "", err
	}
	name := randomHex(16) + ".mp4"
	key := siteHeroKey(sc.institution.ID, name)
	if err := s.store.Put(ctx, key, siteVideoType, bytes.NewReader(data), int64(len(data))); err != nil {
		return "", domain.ErrStorageUnavailable
	}
	previous, err := s.repo.SetSiteVideo(ctx, sc.institution.ID, name, sc.userName)
	if err != nil {
		_ = s.store.Delete(context.WithoutCancel(ctx), key)
		return "", err
	}
	s.dropSiteVideo(ctx, sc.institution.ID, previous)
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Cambió el video de portada del sitio web"})
	s.changed(ctx, sc, "site")
	return name, nil
}

// checkSiteVideo looks at the bytes, not at the name or the type the file came with
func checkSiteVideo(data []byte) error {
	if len(data) > domain.MaxSiteVideoBytes {
		return domain.ErrSiteVideoSize
	}
	if http.DetectContentType(data) != siteVideoType {
		return domain.ErrSiteVideoType
	}
	return nil
}

// RemoveSiteVideo takes the cover video away: the home keeps its cover image
func (s *InstitutionService) RemoveSiteVideo(ctx context.Context, token, slug string) error {
	sc, err := s.scope(ctx, token, slug)
	if err != nil {
		return err
	}
	if !membersManagers[sc.role] {
		return domain.ErrSiteReadOnly
	}
	previous, err := s.repo.SetSiteVideo(ctx, sc.institution.ID, "", sc.userName)
	if err != nil || previous == "" {
		return err
	}
	s.dropSiteVideo(ctx, sc.institution.ID, previous)
	s.audit.Record(ctx, sc.institutionScope, AuditEntry{Module: "institution", Action: domain.AuditUpdate, Entity: "site", EntityID: sc.institution.ID,
		Summary: "Quitó el video de portada del sitio web"})
	s.changed(ctx, sc, "site")
	return nil
}

// OpenSiteVideo streams the current cover video without a session; any other name is not found
func (s *InstitutionService) OpenSiteVideo(ctx context.Context, slug, name string) (SiteHeroFile, error) {
	if !siteVideoNamePattern.MatchString(name) || s.store == nil || !s.store.Ready() {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	inst, site, err := s.siteBySlug(ctx, slug)
	if err != nil {
		return SiteHeroFile{}, err
	}
	if site.HeroVideo != name {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	body, size, err := s.store.Get(ctx, siteHeroKey(inst.ID, name))
	if err != nil {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	return SiteHeroFile{Body: body, Size: size, ContentType: siteVideoType}, nil
}

// dropSiteVideo removes a replaced video; a failure only leaves an orphan file behind
func (s *InstitutionService) dropSiteVideo(ctx context.Context, institutionID, name string) {
	if s.store == nil || !siteVideoNamePattern.MatchString(name) {
		return
	}
	_ = s.store.Delete(context.WithoutCancel(ctx), siteHeroKey(institutionID, name))
}
