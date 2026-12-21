CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL CHECK (project_id > 0),
    name TEXT NOT NULL CHECK (trim(name) <> ''),
    instruction TEXT NOT NULL CHECK (trim(instruction) <> ''),
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    repeat INTEGER NOT NULL CHECK (repeat IN (0,1)),
    cron_formula TEXT,
    started_at TEXT NOT NULL CHECK (started_at <> ''),
    scheduled_at TEXT,
    consumed INTEGER NOT NULL DEFAULT 0 CHECK (consumed IN (0,1)),
    CHECK ((repeat = 1 AND cron_formula IS NOT NULL AND trim(cron_formula) <> '' AND consumed = 0)
        OR (repeat = 0 AND cron_formula IS NULL)),
    CHECK ((enabled = 1 AND consumed = 0) = (scheduled_at IS NOT NULL)),
    -- Shared IDs and a deferred back-reference require a complete triple at commit.
    FOREIGN KEY (id) REFERENCES sessions(id) DEFERRABLE INITIALLY DEFERRED
) STRICT;

CREATE INDEX tasks_project ON tasks(project_id);

CREATE TABLE agents (
    id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE
) STRICT;

CREATE TABLE sessions (
    id INTEGER PRIMARY KEY REFERENCES agents(id) ON DELETE CASCADE,
    thread_id TEXT UNIQUE CHECK (trim(thread_id) <> '')
) STRICT;

CREATE TABLE pending_thread_disposals (
    thread_id TEXT PRIMARY KEY
) STRICT;

CREATE TRIGGER dispose_deleted_session AFTER DELETE ON sessions
WHEN OLD.thread_id IS NOT NULL
BEGIN
    INSERT OR IGNORE INTO pending_thread_disposals VALUES (OLD.thread_id);
END;

CREATE TABLE runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    trigger TEXT NOT NULL CHECK (trigger IN ('manual','scheduled')),
    status TEXT NOT NULL CHECK (status IN ('queued','running','succeeded','failed',
        'cancelled','timed_out','interrupted','skipped')),
    created_at TEXT NOT NULL CHECK (created_at <> ''),
    scheduled_at TEXT,
    started_at TEXT,
    finished_at TEXT,
    instruction TEXT,
    final_answer TEXT,
    error TEXT CHECK (trim(error) <> ''),
    reason TEXT CHECK (reason IN ('busy','downtime')),
    CHECK ((trigger = 'scheduled') = (scheduled_at IS NOT NULL)),
    CHECK ((status = 'skipped') = (reason IS NOT NULL)),
    CHECK (status <> 'skipped' OR trigger = 'scheduled'),
    CHECK ((status IN ('queued','running')) = (finished_at IS NULL)),
    CHECK ((started_at IS NULL) = (instruction IS NULL)),
    CHECK (status = 'cancelled' OR (status IN ('queued','skipped')) = (started_at IS NULL)),
    CHECK ((status = 'succeeded') = (final_answer IS NOT NULL)),
    CHECK ((status IN ('failed','timed_out','interrupted')) = (error IS NOT NULL))
) STRICT;

CREATE UNIQUE INDEX runs_active ON runs(task_id) WHERE status IN ('queued','running');
CREATE INDEX runs_history ON runs(task_id, id DESC);
