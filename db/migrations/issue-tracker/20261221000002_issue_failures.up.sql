CREATE TABLE issue_failure_reports (
    issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
    operation_id TEXT NOT NULL,
    PRIMARY KEY (issue_id, operation_id)
);
