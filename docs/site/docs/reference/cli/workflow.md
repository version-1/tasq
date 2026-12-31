---
id: workflow
title: tq workflow (Legacy)
---

# tq workflow (Legacy)

These commands operate on legacy database records. For managed projects use [tq project settings](project.md#project-settings) to read or change effective configuration. See [Workflow Configuration](../../guides/workflow-configuration.md).

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## `tq workflow show` {#workflow-show}

Show only the stored workflow. Fails when no database record exists.

**Syntax**

```text
tq workflow show --project <key> [--json]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Yes | — | Legacy project key |
| `--json` | bool | No | `false` | JSON output, also available via `--output json` |

**Example**

```sh
tq workflow show --project legacy --json
```

## `tq workflow add` {#workflow-add}

Store or replace an override. Specify exactly one input. Both require YAML front matter containing an object, delimited by lines of `---`, followed by the body.

**Syntax**

```text
tq workflow add --project <key> (--file <path> | --body <text>)
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Yes | — | Legacy project key |
| `--file` | path | Conditional | — | Read a local file |
| `--body` | string | Conditional | — | Supply the complete text |

**Example**

```sh
tq workflow add --project "$PROJECT_KEY" --file workflow.md
```

## `tq workflow remove` {#workflow-remove}

Delete the stored legacy override.

**Syntax**

```text
tq workflow remove --project <key>
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Yes | — | Legacy project key |

**Example**

```sh
tq workflow remove --project "$PROJECT_KEY"
```
