-- Public site and brand of an institution (Configuración › Sitio web): name, contact, colors, the URL of its logo
-- (hosted on a CDN such as Cloudinary; only the URL is kept here) and its cover image (uploaded from the panel and
-- kept in the platform's object storage, AIStor, under sites/<institution_id>/<hero_image>). lt-edu-app reads it for the
-- institution its deployment serves (APP__SITE__INSTITUTION). An institution without a row keeps the platform's own
-- brand, so existing deployments look exactly as before. The logo printed on report cards stays in academic.settings
CREATE TABLE iam.institution_sites (
    institution_id uuid PRIMARY KEY REFERENCES iam.institutions (id) ON DELETE CASCADE,
    -- Brand: empty means "use the platform's own value"
    display_name varchar(120) NOT NULL DEFAULT '',
    tagline varchar(120) NOT NULL DEFAULT '',
    description varchar(300) NOT NULL DEFAULT '',
    logo_url varchar(500) NOT NULL DEFAULT '',
    -- File name of the cover in object storage (<32 hex>.jpg|png|webp); a new upload gets a new name, so the public
    -- URL changes with it and can be cached for good
    hero_image varchar(40) NOT NULL DEFAULT '',
    -- #rrggbb; the panel derives hover, soft and dark-theme shades from them
    primary_color varchar(7) NOT NULL DEFAULT '',
    accent_color varchar(7) NOT NULL DEFAULT '',
    -- Contact shown on the public pages, the footer and the ID cards
    phone varchar(40) NOT NULL DEFAULT '',
    -- Digits only, with country code (51 + 9 digits)
    whatsapp_number varchar(15) NOT NULL DEFAULT '',
    whatsapp_message varchar(200) NOT NULL DEFAULT '',
    email_info varchar(160) NOT NULL DEFAULT '',
    email_support varchar(160) NOT NULL DEFAULT '',
    email_privacy varchar(160) NOT NULL DEFAULT '',
    address varchar(200) NOT NULL DEFAULT '',
    city varchar(120) NOT NULL DEFAULT '',
    maps_url varchar(500) NOT NULL DEFAULT '',
    -- Cover of the home page: small badge, title, subtitle and up to three highlights [{title, text}]
    hero_badge varchar(80) NOT NULL DEFAULT '',
    hero_title varchar(120) NOT NULL DEFAULT '',
    hero_subtitle varchar(300) NOT NULL DEFAULT '',
    highlights jsonb NOT NULL DEFAULT '[]',
    updated_by_name varchar(160) NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT institution_sites_logo_url_check CHECK (logo_url = '' OR logo_url ~ '^https://[^\s<>"]+$'),
    CONSTRAINT institution_sites_hero_image_check CHECK (hero_image ~ '^([0-9a-f]{32}\.(jpg|png|webp))?$'),
    CONSTRAINT institution_sites_maps_url_check CHECK (maps_url = '' OR maps_url ~ '^https://[^\s<>"]+$'),
    CONSTRAINT institution_sites_primary_color_check CHECK (primary_color = '' OR primary_color ~ '^#[0-9a-f]{6}$'),
    CONSTRAINT institution_sites_accent_color_check CHECK (accent_color = '' OR accent_color ~ '^#[0-9a-f]{6}$'),
    CONSTRAINT institution_sites_whatsapp_check CHECK (whatsapp_number ~ '^([0-9]{8,15})?$'),
    CONSTRAINT institution_sites_highlights_check CHECK (jsonb_typeof(highlights) = 'array' AND jsonb_array_length(highlights) <= 3)
);

CREATE TRIGGER institution_sites_touch_updated_at BEFORE UPDATE ON iam.institution_sites
    FOR EACH ROW EXECUTE FUNCTION iam.touch_updated_at();
