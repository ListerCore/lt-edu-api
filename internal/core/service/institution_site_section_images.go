package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"api/internal/core/domain"
)

// Images of the home blocks and their cards (Configuración › Sitio web › Secciones › Contenido) can be an https
// address or a file uploaded here. An uploaded one is kept in the platform's object storage under
// sites/<institution_id>/media/<32 hex>.<ext>, and the section stores only its name. Same types as the cover, the
// same random names (they never repeat, so the public URL is cached for good). The file is stored as soon as it is
// chosen, so the panel preview shows it before Guardar; a name dropped from the sections by a later save is removed

func siteMediaKey(institutionID, name string) string {
	return "sites/" + institutionID + "/media/" + name
}

// isSiteMediaName tells an uploaded image name apart from an https address
func isSiteMediaName(v string) bool { return siteHeroNamePattern.MatchString(v) }

// UploadSiteSectionImage stores an image for a block or card (JPG, PNG or WebP up to domain.MaxSiteSectionImageBytes,
// recognized by its bytes) and returns its file name, for the form to keep in imageUrl. Dirección and the platform
// superadmin may, as they edit the content; the site must be saved first
func (s *InstitutionService) UploadSiteSectionImage(ctx context.Context, token, slug string, body io.Reader) (string, error) {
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
	data, err := io.ReadAll(io.LimitReader(body, domain.MaxSiteSectionImageBytes+1))
	if err != nil {
		return "", domain.ErrStorageUnavailable
	}
	if len(data) > domain.MaxSiteSectionImageBytes {
		return "", domain.ErrSiteImageSize
	}
	contentType := http.DetectContentType(data)
	ext, ok := siteHeroTypes[contentType]
	if !ok || len(data) == 0 {
		return "", domain.ErrSiteImageType
	}
	name := randomHex(16) + ext
	if err := s.store.Put(ctx, siteMediaKey(sc.institution.ID, name), contentType, bytes.NewReader(data), int64(len(data))); err != nil {
		return "", domain.ErrStorageUnavailable
	}
	return name, nil
}

// OpenSiteSectionImage streams an uploaded block image to anyone (it is on the public home). Only well-formed names
// under the institution's own folder are looked up
func (s *InstitutionService) OpenSiteSectionImage(ctx context.Context, slug, name string) (SiteHeroFile, error) {
	if !isSiteMediaName(name) || s.store == nil || !s.store.Ready() {
		return SiteHeroFile{}, domain.ErrNotFound
	}
	inst, _, err := s.siteBySlug(ctx, slug)
	if err != nil {
		return SiteHeroFile{}, err
	}
	body, size, err := s.store.Get(ctx, siteMediaKey(inst.ID, name))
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

// siteMediaNames lists the uploaded images the sections point to
func siteMediaNames(p *domain.SiteSections) map[string]bool {
	out := map[string]bool{}
	if p == nil {
		return out
	}
	for _, sec := range []domain.SiteSection{p.Platform, p.Benefits, p.Modalities, p.Structure, p.Enrollment, p.FAQ, p.CTA} {
		if isSiteMediaName(sec.ImageURL) {
			out[sec.ImageURL] = true
		}
		for _, it := range sec.Items {
			if isSiteMediaName(it.ImageURL) {
				out[it.ImageURL] = true
			}
		}
	}
	return out
}

// dropUnusedSiteMedia removes the uploaded images a save left behind; a failure only leaves an orphan file
func (s *InstitutionService) dropUnusedSiteMedia(ctx context.Context, institutionID string, before, after *domain.SiteSections) {
	if s.store == nil || !s.store.Ready() || before == nil || after == nil {
		return
	}
	kept := siteMediaNames(after)
	for name := range siteMediaNames(before) {
		if !kept[name] {
			_ = s.store.Delete(context.WithoutCancel(ctx), siteMediaKey(institutionID, name))
		}
	}
}
