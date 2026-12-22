CREATE TABLE IF NOT EXISTS global_settings (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	settings TEXT NOT NULL CHECK (json_type(settings) = 'object')
);
INSERT INTO global_settings VALUES (1, '{}');

CREATE TABLE IF NOT EXISTS project_settings (
	project_id INTEGER PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
	settings TEXT NOT NULL CHECK (json_type(settings) = 'object')
);
