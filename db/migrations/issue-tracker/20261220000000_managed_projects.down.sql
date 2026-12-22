-- Refuse to discard managed registrations or expose them to legacy workers.
CREATE TEMP TABLE managed_rollback_guard (n INTEGER CHECK(n = 0));
INSERT INTO managed_rollback_guard SELECT count(*) FROM projects WHERE remote <> '';
DROP TABLE managed_rollback_guard;
DROP TRIGGER projects_immutable_key;
ALTER TABLE projects DROP COLUMN revision;
ALTER TABLE projects DROP COLUMN claimed;
ALTER TABLE projects DROP COLUMN operation;
ALTER TABLE projects DROP COLUMN failure_reason;
ALTER TABLE projects DROP COLUMN status;
ALTER TABLE projects DROP COLUMN base;
ALTER TABLE projects DROP COLUMN remote;
