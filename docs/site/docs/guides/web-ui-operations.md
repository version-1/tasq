---
id: web-ui-operations
title: Web UI Operations
sidebar_position: 2
---

# Web UI Operations

The Web UI is the browser surface for local issue operations. It is most useful when scanning several issues, changing status, or reviewing descriptions and comments with Markdown rendering.

## Start Local Services

```sh
tq migrate
tq service start
tq service status
```

The [default ports](../getting-started/install.md) are `37651` for `issue-tracker` and `37653` for `web`.

If either default port is in use, `tq service start` proposes alternative ports
for both services. Review the addresses and enter `y` to accept them.
To accept without a prompt, run `tq service start -y`.

In `tq service status`, check that `issue-tracker` and `web` are both `running`
and note their ports in the `PORT` column. An old bookmark may point to
another service. Open the current Web UI with this command.

```sh
tq web
```

If the tracker address changes, a running orchestrator keeps using the old
address. Run `tq orchestrator stop` followed by `tq orchestrator start` to
connect it to the new tracker address.

Tasq records the addresses in `$TQ_HOME/system/state.json` and writes logs under `$TQ_HOME/system/log/`.

## Troubleshooting

```mermaid
flowchart TD
  Problem[Web UI does not load] --> Status[Run tq service status]
  Status --> Running{Services running?}
  Running -->|no| Start[Run tq service start]
  Running -->|yes| Logs[Check tq logs web]
  Logs --> Tracker[Check tq logs issue-tracker]
  Tracker --> Migrations{Migration error?}
  Migrations -->|yes| Migrate[Run tq migrate]
  Migrations -->|no| Ports[Confirm local ports are available]
```

If the Web UI loads but issue data is missing, verify that the project is registered and that `tq issue list --project <key>` returns the expected issues.
