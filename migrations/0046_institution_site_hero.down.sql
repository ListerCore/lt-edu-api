-- Fails on purpose while a site keeps four highlights: trim them to three first
ALTER TABLE iam.institution_sites DROP CONSTRAINT institution_sites_highlights_check,
    ADD CONSTRAINT institution_sites_highlights_check CHECK (jsonb_typeof(highlights) = 'array' AND jsonb_array_length(highlights) <= 3);
ALTER TABLE iam.institution_sites DROP COLUMN hero;
