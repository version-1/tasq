---
id: config
title: tq config
---

# tq config

Inspect the configuration of the CLI you are running. See [Configuration](../configuration.md) for file settings.

[Global options and output formats](../cli-reference.md#output)

## `tq config` {#config}

Print the version, commit, profile, `TQ_HOME` override, resolved home, configuration path and effective values. This command does not print the raw YAML or change settings.

**Syntax**

```text
tq config
```

**Example**

```sh
tq --output json config
```

Example excerpt with no home override

```json
{"tqHome":null,"home":"/home/user/.tasq","config":{"author":"demo","maxConcurrentAgents":2}}
```
