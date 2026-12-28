# Tasq 運用

このドキュメントでは、ローカル開発環境、検証コマンド、未決定の設計事項を扱います。所有境界とコンポーネントの責務は [architecture.ja.md](architecture.ja.md) を参照してください。ユーザー向け API サーフェスは [api.ja.md](api.ja.md) を参照してください。

## Development Environment

Docker Compose は、ローカル開発環境を長時間起動する `dev` container と standalone OpenAPI UI container に集約します。`dev` container 内では issue-tracker が container port `8080`、orchestrator が container port `8081`、Agent がループバックの `8082`、Go Web サーバーが container port `3000` で待ち受けます。

ホストでの起動は[インストール](../site/i18n/ja/docusaurus-plugin-content-docs/current/getting-started/install.md)を参照してください。起動前に4つの実行ファイルと3つのデータベースのスキーマを確認します。サービスが稼働中の場合は重複起動を拒否します。`tq orchestrator start` はトラッカーの稼働中に停止した Orchestrator だけを起動するときに使います。

推奨コマンド:

- `make run-issue-tracker`
- `make run-orchestrator`
- `make dev-up`
- `make run-agent`
- `make run-web`
- `make run-tui`
- `make dev-ports`
- `make dev-codex-login`

`tq` のコマンド仕様は、利用者向けの [CLI リファレンス](../site/i18n/ja/docusaurus-plugin-content-docs/current/reference/cli-reference.md)を参照してください。Compose 固有の実行方法は [Compose 開発環境での `tq`](../references/tq.ja.md)に、開発用ターゲットは [Makefile リファレンス](../references/makefile.ja.md)に記載しています。

`make build-tq` はホスト用の `tq` binary を `./bin/tq` に build し、release build と同じ共有 build-info ldflags variable を通じて現在の short commit hash を `tq version` に注入します。

`make dev-up` は OpenAPI UI を起動し、`dev` container 内で issue-tracker、orchestrator、agent、web-ui を起動します。実行時状態は `$TQ_HOME` 配下に保存され、container 内の既定値は `/workspace/.tasq` です。`run-all` step はサービス起動前に migration を明示的に適用します。`make dev-codex-login` は device auth を使い、Codex の認証情報を `codex-home` Docker volume に永続化します。

## Verification

現在の検証コマンド:

```sh
go test ./...
```

```sh
cd cmd/web/frontend
npm run typecheck
npm run build
```

手動検証:

1. `make dev-up` で開発環境を起動する。
2. UI または `tq` で課題を作成・更新する。
3. issue-tracker のサマリーに課題の状態変更が反映されることを確認する。
4. 表示された orchestrator URL で実行時調査機能を確認する。

Web サーバーは `/tracker/*` を issue-tracker に、`/orchestrator/*` を orchestrator にプロキシします。Compose では、`make run-web` が dev container 内の `127.0.0.1:8080` と `127.0.0.1:8081` を backend URL として Web サーバーを起動します。

## Open Decisions

- 外部 tracker 同期を issue-tracker 内に置くか、provider interface の背後に置くか。
- 本番向けの認証、認可、ネットワーク公開。
- 完全な Codex transcript を SQLite に残すか、filesystem artifact に移すか。
