# Tasq 設計

Tasq の設計ドキュメントは、関心ごとに分割しています。

- [Architecture](design/architecture.ja.md): 所有境界、コンポーネント、依存関係、状態の所有者、現在の MVP の動作。
- [Managed Project](design/managed-project.ja.md) でリポジトリ管理の責務、権限、段階移行を説明します。
- [API](design/api.ja.md): issue-tracker API サーフェスと CLI コマンドの対応関係。
- [Agent](design/agent.ja.md) では、計画中の管理 API、予定の計算、Run の状態遷移と復旧を定義します。
- [Configuration](design/configuration.ja.md): ローカルホームディレクトリ、実行時状態、Compose 開発設定。
- [Schema](design/schema.ja.md): エンティティフィールド仕様と検証ルール。
- [Project Document Artifacts](design/project-document-artifacts.ja.md): Markdown artifact のプロジェクト所有、任意の課題関連、migration の動作。
- [Status](design/status.ja.md): 課題 status、派生的なキュー状態、想定されるワークフロー遷移。
- [System Prompts](design/system-prompts.ja.md): orchestrator が注入するタスク開始時・再開時の prompt。
- [Operations](design/operations.ja.md): ローカル開発環境、検証、未決定事項。
- [Deployment](design/deployment.ja.md): release tag 作成、GitHub Actions、GoReleaser のデプロイフロー。
- [Release Binary Startup](design/release-binary-startup.ja.md): README Getting Started flow 向けの binary-only startup requirements。

Web UI の構造とスタイル規約は [design/web.ja.md](design/web.ja.md) を参照してください。
