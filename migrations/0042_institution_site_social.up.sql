-- Social networks of an institution's public site (Configuración › Sitio web): the full https address of each profile.
-- Empty for every existing site, and an empty one shows no button, so nothing changes until someone fills them in
ALTER TABLE iam.institution_sites
    ADD COLUMN facebook_url varchar(300) NOT NULL DEFAULT '',
    ADD COLUMN instagram_url varchar(300) NOT NULL DEFAULT '',
    ADD COLUMN youtube_url varchar(300) NOT NULL DEFAULT '',
    ADD COLUMN tiktok_url varchar(300) NOT NULL DEFAULT '';
