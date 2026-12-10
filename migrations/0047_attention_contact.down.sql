DROP TABLE IF EXISTS attention.contact_requests;
-- 0044 lives in the same schema and is rolled back first; RESTRICT keeps anything else that may live there
DROP SCHEMA IF EXISTS attention RESTRICT;
