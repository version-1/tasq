ALTER TABLE projects ADD COLUMN remote TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN base TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN status TEXT NOT NULL DEFAULT 'ready' CHECK(status IN ('pending','cloning','ready','failed','archived','deleting'));
ALTER TABLE projects ADD COLUMN failure_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN operation TEXT NOT NULL DEFAULT '' CHECK(operation IN ('','clone','sync','purge'));
ALTER TABLE projects ADD COLUMN claimed INTEGER NOT NULL DEFAULT 0 CHECK(claimed IN (0,1));
ALTER TABLE projects ADD COLUMN revision INTEGER NOT NULL DEFAULT 1;

CREATE TRIGGER projects_immutable_key
BEFORE UPDATE OF key ON projects WHEN OLD.key <> NEW.key
BEGIN
    SELECT RAISE(ABORT, 'project key is immutable');
END;
