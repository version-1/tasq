---
id: api
title: tq api
---

# tq api

Call an [Issue Tracker API](../api.md) operation when there is no dedicated CLI command.

[Global options and output formats](../cli-reference.md#output)

## `tq api` {#api}

Only allowed method and path pairs are accepted. Use an unencoded absolute `/api/v1/...` path. Full URLs, fragments, dot segments, empty segments and trailing slashes are rejected.

**Syntax**

```text
tq api <method> <path> [--query key=value] [--header 'Name: value'] [--data value|@file|-]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--query` | key=value | No | — | Repeat to append parameters |
| `--header` | string | No | — | Repeat for multiple headers. Transport headers are restricted. |
| `--data` | string | No | — | Literal, `@file` or `-` for stdin. Only POST, PUT and PATCH. |

Writes and deletes do not prompt. Requests time out after 10 seconds without following redirects. The raw response bypasses `--output`. Exit codes are `0` for 2xx, `1` for HTTP or transport failures and `2` for invalid input or a disallowed route.

**Example**

```sh
tq api GET /api/v1/issues --query states=ready
```

The following **creates an issue** from a JSON request file. Inspect the file and destination first.

```sh
tq api POST /api/v1/issues --header 'X-Request-ID: local-123' --data @request.json
```
