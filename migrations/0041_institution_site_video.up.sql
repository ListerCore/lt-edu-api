-- Optional cover video of an institution's public site (Configuración › Sitio web): an MP4 kept in object storage under
-- sites/<institution_id>/<hero_video>, next to the cover image. Only the "vivid" style plays it, on wide screens; the
-- image stays as its poster. Empty for every existing site, so nothing changes until someone uploads one
ALTER TABLE iam.institution_sites ADD COLUMN hero_video varchar(40) NOT NULL DEFAULT '',
    ADD CONSTRAINT institution_sites_hero_video_check CHECK (hero_video ~ '^([0-9a-f]{32}\.mp4)?$');
