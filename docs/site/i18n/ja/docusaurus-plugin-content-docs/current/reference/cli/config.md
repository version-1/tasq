---
id: config
title: tq config
---

# tq config

実行中の CLI の設定を確認します。設定ファイルの項目は[設定リファレンス](../configuration.md)を参照してください。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq config` {#config}

バージョン、コミット、ビルド種別、`TQ_HOME` の指定値、使用中のホーム、設定ファイルのパス、適用値を表示します。YAML 本文の出力や設定の変更は行いません。

**構文**

```text
tq config
```

**使用例**

```sh
tq --output json config
```

ホームを指定していないときの出力例（抜粋）

```json
{"tqHome":null,"home":"/home/user/.tasq","config":{"author":"demo","maxConcurrentAgents":2}}
```
