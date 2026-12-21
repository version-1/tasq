# v0.5.x サイトの仕様照合（#117）

[英語版](site-audit-117.md)

サイトの d10c656 で、docs/site/docs と docs/site/i18n/ja/docusaurus-plugin-content-docs/current の各19ページを対象に静的照合した。基準は v0.5.0（3326758）。保存版 0.4.x と開発版の管理機能は対象外。下表のパスには両方のルートで .md を付ける。各行の修正案は英日双方の確認条件を兼ねる。

| ページ | 差異・影響と確認条件 | 根拠 |
| --- | --- | --- |
| reference/cli-reference, reference/api | `project remove` を復元可能なアーカイブと誤認して Issue や添付を失う恐れがある。restore/purge の案内を外し、削除対象、作業ディレクトリの保持、単独 tracker の履歴確認と組み込み時の実行中拒否（各409）を区別する。 | docs/openapi/issue-tracker.yml DELETE /api/v1/projects/{id}, internal/cli/tq/project.go |
| reference/cli-reference | URL、--slug、--base、--all や非対応の管理・移行操作で失敗する。add [--key KEY] [path]、check [KEY]、list のローカル例に直し、開発版専用の操作を分離する。 | docs/openapi/issue-tracker.yml /api/v1/projects, internal/cli/tq/{command,project}.go |
| reference/cli-reference | `issue create` の `--project` を省略可能とする表記と自動選択の説明では作成に失敗する。作成例に --project KEY と --title を必ず含め、list のみ省略可能と明記する。 | docs/openapi/issue-tracker.yml CreateIssueInput, internal/cli/tq/command_issue.go |
| reference/configuration | DB 管理との説明では実効上限を調整できない。config.yaml の max_concurrent_agents（既定10）と WORKFLOW.md の agent.max_concurrent_agents の小さい方を採用する例を示す。 | docs/design/configuration.md § Resolution Order |
| guides/workflow-configuration | 読み込まれないとの説明と tqdev project settings では公開版を設定できない。リポジトリ、保存済み上書き、ホームの順と次回 dispatch への適用を YAML 例で示す。 | docs/symphony/DEVIATIONS.md § Workflow Path Selection, docs/symphony/WORKFLOW_CONTRACT.md, internal/cli/tq/workflow.go |
| guides/workflow-configuration | 同じ checkout が残る前提では復旧を誤る。bash -lc、hooks.timeout_ms（既定60,000ミリ秒、正値）、after_create 失敗時の部分削除、before_run の試行中止、後処理2種の警告継続を示す。 | docs/symphony/SPEC.md §5.3.4, docs/symphony/WORKFLOW_CONTRACT.md § Supported Fields |
| getting-started/install, guides/web-ui-operations | 固定との断定では誤ったサービスに接続しうる。37651/37653 は既定とし、代替の承認または -y、service status による確認、tracker 変更時の orchestrator 再起動を示す。 | docs/design/operations.md, docs/design/release-binary-startup.md |
| getting-started/agent-tutorial | service start だけでは ready のまま待ち続ける。必要な migrate orchestrator と orchestrator start/status を実行前の条件に含める。 | docs/design/operations.md, docs/symphony/DEVIATIONS.md § Explicit Managed Execution |
| guides/update-tasq, reference/cli-reference | 全サービスが戻ると誤認して実行が止まる。更新後は tracker と Web のみ起動し、実行再開には別途 orchestrator の移行確認・起動が必要と明記する。 | internal/cli/tq/update.go defaultUpdateRunner, docs/design/operations.md |
| getting-started/concepts/issue-tracker, getting-started/concepts/overview, getting-started/agent-tutorial | 完了や終端との表現では待機理由が不明。cancelled・duplicate への遷移と blocked から ready への再投入を図に含め、標準経路と API 制約を区別し、done/cancelled/duplicate のみ依存解消、blocked/failed は pending と示す。 | docs/design/status.md, docs/openapi/issue-tracker.yml /api/v1/queue |
| getting-started/concepts/issue-tracker, guides/recover-blocked-session, reference/api | 手動復旧と自動応答が重複しうる。既定 OFF、有効時の blocked → ready、受付時の in_progress、5回上限、失敗時の停止と blocked 復帰、API の役割を記す。 | docs/design/status.md § Issue Auto OK, docs/symphony/DEVIATIONS.md § Issue Auto OK, docs/openapi/issue-tracker.yml /api/v1/issues/{id}/auto-ok-result |

英語の reference/configuration は Web 停止時の起動主体が曖昧。日本語と同様に、web コマンドは失敗し、利用者が service start を実行する必要があると明示する（internal/cli/tq/command.go の web 処理）。
