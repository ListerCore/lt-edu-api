-- Director of the CEBA demo. A database seeded from scratch only had the virtual tutor (0010) when the Go step
-- go:0007_demo_teaching ran, and that step skips institutions that already have staff, so demo-eba had no director:
-- the actas of 0007 and 0009 had no signer and cmd/demosessions opened no director session. Nothing is added where
-- a director already exists. Fictitious data
WITH inst AS (SELECT id FROM iam.institutions WHERE slug = 'demo-eba')
INSERT INTO people.staff (institution_id, code, document_type, document_number, given_names, surnames, email, phone, position, is_teacher, specialty, hired_on)
SELECT inst.id, 'P-0100', 'dni', '41870100', 'Marco Antonio', 'Ccahuana Palomino', 'marco.ccahuana00@personal.test', '966100100', 'Director(a)', false, '', '2026-03-02'
FROM inst
WHERE NOT EXISTS (SELECT 1 FROM people.staff st WHERE st.institution_id = inst.id AND st.position ILIKE 'Director%')
ON CONFLICT DO NOTHING;

-- The director signs what 0007 and 0009 expected (actas de ubicación, actas consolidadas and certificates), only
-- where no director signs them yet
WITH inst AS (SELECT id FROM iam.institutions WHERE slug = 'demo-eba'),
dir AS (
    SELECT st.id, st.institution_id FROM people.staff st JOIN inst ON inst.id = st.institution_id
    WHERE st.position ILIKE 'Director%' ORDER BY st.created_at LIMIT 1
)
INSERT INTO documents.signers (institution_id, kind, staff_id, position, sort)
SELECT dir.institution_id, k.kind, dir.id, 'Director del CEBA', k.sort
FROM dir, (VALUES ('placement', 1), ('evaluation_record', 2), ('certificate', 1)) AS k (kind, sort)
WHERE NOT EXISTS (SELECT 1 FROM documents.signers s WHERE s.institution_id = dir.institution_id AND s.kind = k.kind AND s.position = 'Director del CEBA')
ON CONFLICT DO NOTHING;
