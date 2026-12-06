-- Design of an institution's public site, set by the platform superadmin only (dirección edits the content):
-- {style, order: [block…], variants: {block: variant}}. '{}' means the defaults (modern style, the usual order and the
-- first variant of every block). Logo and colors, already columns, follow the same rule from now on
ALTER TABLE iam.institution_sites ADD COLUMN design jsonb NOT NULL DEFAULT '{}',
    ADD CONSTRAINT institution_sites_design_check CHECK (jsonb_typeof(design) = 'object');
