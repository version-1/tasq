DROP TRIGGER IF EXISTS record_issue_status_change;
ALTER TABLE issues DROP COLUMN status_changed_at;
