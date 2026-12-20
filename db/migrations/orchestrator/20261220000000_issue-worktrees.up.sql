CREATE TABLE issue_worktrees (
    issue_id INTEGER PRIMARY KEY,
    project_id INTEGER NOT NULL,
    path TEXT NOT NULL UNIQUE,
    branch TEXT NOT NULL,
    UNIQUE(project_id, branch)
);
