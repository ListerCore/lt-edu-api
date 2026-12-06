-- Sections of an institution's home page below the cover (Configuración › Sitio web › Secciones de la portada):
-- benefits, forms of attention, cycles and grades, enrollment, frequent questions and the closing call to action.
-- Each one is {enabled, title, subtitle, items: [{key, title, text}]}; the API validates its shape and limits.
-- '{}' means "never saved": lt-edu-app shows the suggested texts of the institution's kind until dirección saves them
ALTER TABLE iam.institution_sites ADD COLUMN sections jsonb NOT NULL DEFAULT '{}',
    ADD CONSTRAINT institution_sites_sections_check CHECK (jsonb_typeof(sections) = 'object');
