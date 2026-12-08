-- Optional group of a subject inside its plan: the campo del conocimiento of a CEBA, or whatever each institution uses
-- (Letras, Ciencias, Talleres…). Free text, so no list is fixed here. Empty for every existing subject, and a plan
-- without groups is shown as before
ALTER TABLE academic.subjects ADD COLUMN group_name varchar(80) NOT NULL DEFAULT '';
