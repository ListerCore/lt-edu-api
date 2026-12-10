-- Destroys every filed sheet: back the attention schema up first (make db/backup)
DROP TRIGGER IF EXISTS complaints_no_delete ON attention.complaints;
DROP TRIGGER IF EXISTS complaints_guard ON attention.complaints;
DROP FUNCTION IF EXISTS attention.forbid_complaint_delete();
DROP FUNCTION IF EXISTS attention.guard_complaint();
DROP TABLE IF EXISTS attention.non_working_days;
DROP TABLE IF EXISTS attention.complaints;
DROP TABLE IF EXISTS attention.complaint_counters;
