ALTER TABLE issues ADD COLUMN status_changed_at TEXT;
UPDATE issues SET status_changed_at = updated_at;

CREATE TRIGGER IF NOT EXISTS record_issue_status_change
AFTER UPDATE OF status ON issues
WHEN OLD.status <> NEW.status
BEGIN
    UPDATE issues SET status_changed_at = NEW.updated_at WHERE id = NEW.id;
END;
