# リリースバイナリ起動メモ

English counterpart: [release-binary-startup.md](release-binary-startup.md).

## リリース成果物

4サービス構成の配布物には `tq`、`issue-tracker`、`orchestrator`、`agent`、`web` を含めます。
GoReleaser の実行前に `cmd/web/frontend/apps/issue-tracker/dist` をビルドします。Web に画面を埋め込むため、利用者は Node.js や別のフロントエンド用ディレクトリを用意する必要がありません。

## 管理起動

インストーラーは `tq` を公開コマンドの配置先に、4サービスを `$TQ_HOME/system/bin` に配置します。起動時にはこの場所を確認します。ファイルが不足している場合や実行権限がない場合は、同じホームに対応する配布物を再インストールします。

マイグレーションの順序、ポートの選択、起動確認は[インストール](../site/i18n/ja/docusaurus-plugin-content-docs/current/getting-started/install.md)を参照してください。データベース、ログ、接続先情報の場所は[設定](../site/i18n/ja/docusaurus-plugin-content-docs/current/reference/configuration.md)に記載しています。

起動時にトラッカーと Agent の URL が Web に渡されます。`-agent-url` がないと Web は `/agent/` に 503 を返します。配布物の動作確認では、プロセスの起動に加え、Web で画面、課題一覧、[Agent タスク](../site/i18n/ja/docusaurus-plugin-content-docs/current/guides/agent-tasks.md)を開き、転送も確認します。
