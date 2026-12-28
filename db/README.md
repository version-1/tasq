# Database Management

Tasq manages SQLite schema changes with versioned migration files.

Service startup does not create or modify schema objects automatically. The issue-tracker and
orchestrator stores only check whether migrations are pending. If pending migrations exist, service
startup fails with guidance to run `tq migrate`.

## Layout

- `db/migrations/issue-tracker/`: ordered migrations for the issue-tracker database.
- `db/migrations/orchestrator/`: ordered migrations for the orchestrator database.
- `db/schema/issue_tracker.sql`: reference snapshot of the issue-tracker schema after all migrations.
- `db/schema/orchestrator.sql`: reference snapshot of the orchestrator schema after all migrations.

`db/schema/*.sql` files are documentation and review aids. Runtime code must not embed or execute
them for startup schema changes.

## Migration Files

Each migration is a pair of SQL files:

```text
<version>_<name>.up.sql
<version>_<name>.down.sql
```

Versions are timestamp-like strings and are applied in lexical order. Every `.up.sql` file must have
a matching `.down.sql` file.

## Commands

### Agent

Run `tq migrate agent` to apply `db/migrations/agent/` to
`$TQ_HOME/system/data/agent.sqlite`. Check progress with `tq migrate agent status`.
`tq migrate agent down` reverses the latest Agent migration. Reversing the
initial migration deletes all Agent data. These commands leave both other
databases untouched. See `db/schema/agent.sql` for the snapshot.

Only the numeric Project ID crosses the service boundary. Task, Agent and
Session share one primary key. A deferred foreign key requires all three
records at commit. Enable foreign keys on every connection. The Session starts
with a null thread ID. Deleting a Task cascades to its Agent, Session and Runs.
Deletion also queues the bound thread ID for disposal in the same transaction.
A partial unique index allows one queued or running Run per Task. Claiming a
Run captures the instruction, so edits leave prior results intact.

### Issue tracker

Apply pending issue-tracker migrations:

```sh
tq migrate
```

Roll back one issue-tracker migration:

```sh
tq migrate down
```

Inspect applied and pending migrations:

```sh
tq migrate status
```

In the dev container workflow, use:

```sh
make run-migrate
```

`make dev-up` runs migrations through `run-all` before starting services.

## Changing Schema

When changing a database schema:

1. Add a new migration pair under the target database directory.
2. Update the matching `db/schema/*.sql` reference snapshot.
3. Add or update tests for migration behavior and affected store behavior.
4. Run `go test ./...`.

Do not add inline schema migration code to store startup. Schema changes must be represented by
migration files so applied state is visible in `schema_migrations`.

