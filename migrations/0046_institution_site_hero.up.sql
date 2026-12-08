-- Optional content of the split cover ("split_showcase", chosen by the platform superadmin in design.variants.hero):
-- {promo: {enabled, label, oldValue, value, note}, primaryCta: {label, href, icon}, slides: [{kind, url, alt, posterUrl}]}.
-- Dirección edits it like the rest of the content (it is not part of design). '{}' means "not set": the split cover
-- then builds itself from the cover texts, the highlights, the cover image and the logo, so nothing is required.
-- Numbered 0046 because 0041–0045 are taken by other branches of this repository
ALTER TABLE iam.institution_sites ADD COLUMN hero jsonb NOT NULL DEFAULT '{}',
    ADD CONSTRAINT institution_sites_hero_check CHECK (jsonb_typeof(hero) = 'object');

-- Up to four highlights (it was three), each with an optional icon; every stored site already fits
ALTER TABLE iam.institution_sites DROP CONSTRAINT institution_sites_highlights_check,
    ADD CONSTRAINT institution_sites_highlights_check CHECK (jsonb_typeof(highlights) = 'array' AND jsonb_array_length(highlights) <= 4);
