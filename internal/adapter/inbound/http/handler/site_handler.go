package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"api/internal/core/domain"
	"api/internal/core/service"
)

// SiteHandler uploads, removes and serves the cover image and video of an institution's public site (Configuración › Sitio
// web). The rest of the site goes over gRPC and REST (institution.v1 GetSite / SaveSite / GetPublicSite)
type SiteHandler struct {
	institution *service.InstitutionService
	logger      zerolog.Logger
}

func NewSiteHandler(institution *service.InstitutionService, logger zerolog.Logger) *SiteHandler {
	return &SiteHandler{institution: institution, logger: logger}
}

// UploadHero: multipart with one "file" → 200 {hero_image}
func (h *SiteHandler) UploadHero(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fail(c, h.logger, domain.ErrSiteHeroType)
	}
	if header.Size > domain.MaxSiteHeroBytes {
		return fail(c, h.logger, domain.ErrSiteHeroSize)
	}
	file, err := header.Open()
	if err != nil {
		return fail(c, h.logger, errInvalidBody)
	}
	defer file.Close()
	name, err := h.institution.UploadSiteHero(c.Context(), bearer(c), c.Params("slug"), file)
	if err != nil {
		return fail(c, h.logger, err)
	}
	return c.JSON(fiber.Map{"hero_image": name})
}

// RemoveHero → 204
func (h *SiteHandler) RemoveHero(c fiber.Ctx) error {
	if err := h.institution.RemoveSiteHero(c.Context(), bearer(c), c.Params("slug")); err != nil {
		return fail(c, h.logger, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// Hero streams the current cover to anyone. Its name changes on every upload, so it is cached for good
func (h *SiteHandler) Hero(c fiber.Ctx) error {
	file, err := h.institution.OpenSiteHero(c.Context(), c.Params("slug"), c.Params("file"))
	if err != nil {
		return fail(c, h.logger, err)
	}
	c.Set(fiber.HeaderContentType, file.ContentType)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
	// fasthttp closes the object once it is sent
	return c.SendStream(file.Body, int(file.Size))
}

// UploadSectionImage: multipart with one "file" → 200 {image}: the name the form keeps in a block's or card's imageUrl
func (h *SiteHandler) UploadSectionImage(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fail(c, h.logger, domain.ErrSiteImageType)
	}
	if header.Size > domain.MaxSiteSectionImageBytes {
		return fail(c, h.logger, domain.ErrSiteImageSize)
	}
	file, err := header.Open()
	if err != nil {
		return fail(c, h.logger, errInvalidBody)
	}
	defer file.Close()
	name, err := h.institution.UploadSiteSectionImage(c.Context(), bearer(c), c.Params("slug"), file)
	if err != nil {
		return fail(c, h.logger, err)
	}
	return c.JSON(fiber.Map{"image": name})
}

// SectionImage streams an uploaded block image to anyone; names never repeat, so it is cached for good
func (h *SiteHandler) SectionImage(c fiber.Ctx) error {
	file, err := h.institution.OpenSiteSectionImage(c.Context(), c.Params("slug"), c.Params("file"))
	if err != nil {
		return fail(c, h.logger, err)
	}
	c.Set(fiber.HeaderContentType, file.ContentType)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
	return c.SendStream(file.Body, int(file.Size))
}

// UploadVideo: multipart with one "file" → 200 {hero_video}
func (h *SiteHandler) UploadVideo(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fail(c, h.logger, domain.ErrSiteVideoType)
	}
	if header.Size > domain.MaxSiteVideoBytes {
		return fail(c, h.logger, domain.ErrSiteVideoSize)
	}
	file, err := header.Open()
	if err != nil {
		return fail(c, h.logger, errInvalidBody)
	}
	defer file.Close()
	name, err := h.institution.UploadSiteVideo(c.Context(), bearer(c), c.Params("slug"), file)
	if err != nil {
		return fail(c, h.logger, err)
	}
	return c.JSON(fiber.Map{"hero_video": name})
}

// RemoveVideo → 204
func (h *SiteHandler) RemoveVideo(c fiber.Ctx) error {
	if err := h.institution.RemoveSiteVideo(c.Context(), bearer(c), c.Params("slug")); err != nil {
		return fail(c, h.logger, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// Video streams the current cover video to anyone, whole: lt-edu-app answers the browser's byte ranges
func (h *SiteHandler) Video(c fiber.Ctx) error {
	file, err := h.institution.OpenSiteVideo(c.Context(), c.Params("slug"), c.Params("file"))
	if err != nil {
		return fail(c, h.logger, err)
	}
	c.Set(fiber.HeaderContentType, file.ContentType)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
	return c.SendStream(file.Body, int(file.Size))
}
