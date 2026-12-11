-- Plantillas propias del sitio web (Configuración › Sitio web › Plantillas): el diseño de un sitio (colores, portada,
-- secciones, Nosotros, avisos y apariencia) que la plataforma guarda para reutilizarlo en cualquier institución.
-- Son de la plataforma, no de una institución: solo el superadmin las lista, guarda y borra. Tabla nueva, nada
-- existente cambia

CREATE TABLE iam.site_templates (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name varchar(80) NOT NULL,
    description varchar(240) NOT NULL DEFAULT '',
    -- El sitio sin datos propios de la institución (nombre, logo, contacto, redes, portada subida), como lo guarda
    -- iam.institution_sites: sections, design, hero y textos de portada
    content jsonb NOT NULL DEFAULT '{}',
    created_by_name varchar(160) NOT NULL DEFAULT '',
    updated_by_name varchar(160) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT site_templates_name_check CHECK (btrim(name) <> '')
);

CREATE INDEX idx_iam_site_templates_updated ON iam.site_templates (updated_at DESC);

CREATE TRIGGER site_templates_touch_updated_at BEFORE UPDATE ON iam.site_templates
    FOR EACH ROW EXECUTE FUNCTION iam.touch_updated_at();
