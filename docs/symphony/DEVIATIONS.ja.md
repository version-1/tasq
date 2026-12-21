# Tasq Symphony 差分

このドキュメントは、Tasq と上流の Symphony サービス仕様
[SPEC.md](SPEC.md) の意図的な差分を記録します。

Tasq は、オーケストレーション、ワークスペース、ワークフロー、エージェント実行器、トラッカー、
可観測性の方向性として Symphony 仕様を使います。ただし Tasq には、課題状態を所有するローカルの
issue-tracker サービスが既にあるため、一部の実装方針は異なります。

## Managed Project 導入後の差分（#89）

[Managed Project の設計](../design/managed-project.ja.md) に従って実行します。旧 DB 設定は移行まで保持します。

- 第5〜6章・第12章。リポジトリのワークフローファイルとその再読み込みを廃止し、設定とプロンプトを DB で管理します。割り当てごとに既定値、全体設定、プロジェクト設定の順に適用します。
- 第7〜9章。実行の割り当てにはプロジェクトの準備状態も確認します。Orchestrator がベアクローンと作業ツリーを用意し、課題終了後も既定で7日間保持してローカル変更を保護します。プロジェクトの削除要求はアーカイブと保護条件付きの完全削除に分けます。
- 第15章。エージェントとフックに課題単位の書き込み制限を適用し、必要な Git 管理領域と許可したキャッシュを例外とします。参照とオブジェクトの共有により隔離には限界があります。

## 明示的な Managed Execution

`tq service start` はローカルの issue-tracker と Web UI だけを起動します。managed execution は `tq orchestrator start` で明示的に起動します。issue-tracker は orchestrator runstore を開かず、orchestrator の稼働状態によって課題、queue、Auto OK の契約を変えません。Web と TUI は、接続先 orchestrator に対する `GET /health` を確認してから実行用の操作を表示します。

履歴を database を開いたり migration したりせず保全するため、orchestrator database が存在する場合、または存在確認できない場合は project deletion を拒否します。削除前に履歴を確認してクリーンアップする必要があります。

## Tracker Adapter

Tasq は Symphony 仕様の Section 11 で説明されている Linear トラッカークライアントを実装しません。

代わりに、Tasq はローカルの issue-tracker API をトラッカーアダプター境界として扱います。

- issue-tracker は課題状態とプロジェクトデータを所有します。
- issue-tracker は課題の依存エッジを所有し、派生的な queue 状態を計算します。
- orchestrator はワークスペースレコード、メタデータ、ライフサイクルの振る舞いを所有します。
- issue-tracker はトラッカーアダプターからの読み取り用に、課題一覧、課題状態問い合わせ、queue エンドポイントを公開します。
- orchestrator は過去の実行と runner event のデータを自身の SQLite ストアに保持します。

これにより、外部トラッカー連携を orchestrator から外し、リポジトリの既存サービス境界
を維持します。

Tasq の dispatch queue は、`queued` と `pending` を永続化された orchestrator 所有の課題状態ではなく、
issue-tracker API レスポンス上の派生状態として扱う点で Symphony の worker scheduling と異なります。
orchestrator は `GET /api/v1/queue` をポーリングし、`queued` 配列だけを dispatch します。`pending` の課題は
依存先の状態変更後に issue-tracker が queued と分類するまで無視します。

Tasq は、ローカル issue-tracker の作成境界でも初期依存関係を受け付けます。
`POST /api/v1/issues` は課題作成時に `dependency_ids` を含めることができます。Symphony は依存関係を、
トラッカーのリレーションから導出される正規化済みトラッカーデータ（`blocked_by`）としてモデル化しており、
ローカルの課題作成 write contract は定義していません。Tasq はこの書き込み側の依存関係 contract を
issue-tracker サービスに置くことで、依存関係の検証、cycle 防止、派生 queue 分類を同じ境界で所有します。

## Workflow Front Matter Contract

旧 DB 設定の フロントマターは、Symphony のフロントマタースキーマの上に重ねた、小さな Tasq 固有の契約です。[WORKFLOW_CONTRACT.ja.md](WORKFLOW_CONTRACT.ja.md) を、サポート対象の全フィールド、検証規則、実行時の挙動の正典とします。

次の表には、Symphony との差分、すなわち Tasq 拡張と Tasq がサポートしないフィールドだけを記載します。

| フィールド | Symphony の対応 | Tasq の対応 | 差分 |
| --- | --- | --- | --- |
| `workspace.source` | ✓ | ✗ | Tasq は代わりに `workspace.root` 配下に Git worktree を作成します。 |
| `agent.continuation_turns_enabled` | ✗ | ✓ | Tasq 拡張です。 |
| `agent.max_retry_attempts` | ✗ | ✓ | Tasq 拡張です。 |
| `tasq.task_work_prompt` | ✗ | ✓ | Tasq 拡張です。 |

Symphony との差分:

- 有効な DB 設定 は、課題のキュー投入または割り当て時にプロジェクトごとに解決されます。
  すでに実行中の作業に対する動的な監視と再読み込みは延期されています。
- ワークフローパスの選択では、プロセスレベルの明示的なワークフローパスや cwd の既定値を使いません。
  Tasq はプロジェクトごとに有効なワークフローを解決します。優先順位は [ワークフロー設定](../site/i18n/ja/docusaurus-plugin-content-docs/current/guides/workflow-configuration.md) を参照してください。
- Codex app-server のオーケストレーションは内部的に transport に依存せず、Tasq は stdio と websocket の
  transport パッケージを含みます。本番のワークフロー実行では、まだ stdio subprocess transport を
  起動します。実行時の transport 選択と実 Codex websocket server との結合検証は延期されています。

## Workspace Key

Symphony は `MT-649` のような `issue.identifier` からワークスペースキーを導出します。
Tasq は正式な課題識別子として `issue-<ID>` を意図的に使い、ワークスペース名にも同じ値を
使います。例: `issue-42`。

理由:

- Tasq のローカル issue-tracker は、安定した数値 ID を持つ課題を所有します。
- Tasq は現在、人間が読める外部トラッカー識別子を別フィールドとしてモデル化していません。
- `issue-<ID>` を使うことで、Linear 固有のフィールドをローカルの課題契約に追加せずに、ワークスペースパスを
  決定的に保てます。

同じワークスペースキー規約は、ワークスペースメタデータ、起動時の終端状態クリーンアップ、
アクティブ実行の整合処理でも使われます。

## Current Implementation Gap

現在の orchestrator は Symphony 準拠に向けて段階的に移行しています。まだ完全な Symphony
実装ではありません。

実装済み、または進行中:

- Symphony front matter の小さなサポート対象サブセットを使ったワークフローファイルの読み込み。
- 有効なワークフローの解決は、プロジェクトごとにキュー投入または割り当て時点で行われます。
  すでに実行中の作業に対する実行時の再読み込みは意図的に延期されています。
- ワークスペースルートの解決と、サニタイズ済みの課題ごとのワークスペースディレクトリ。
- `hooks.timeout_ms` を含むワークスペースライフサイクル hook。
- シミュレーション実装と Codex app-server subprocess 実装を持つ runner interface。
- stdio と websocket transport 実装を持つ Codex app-server transport 契約。
- SQLite への runner event ログ記録とワークスペースメタデータレコード。
- live Codex app-server thread に対する、設定で制御される継続ターン。
- 新しい app-server subprocess を起動し、永続化済み thread state に再接続する worker run 間の
  再試行と再開。
- 上限付き指数バックオフを使う in-process の再試行スケジューリング。
- 終端または非アクティブな課題状態と停止処理のための、アクティブ実行の整合処理。
- 初回ワークスペース作成時の Git worktree ワークスペース作成。
- クリーンアップメタデータを伴う、終端および failed/cancelled ワークスペースのクリーンアップ。
  古い thread/rollout artifact のクリーンアップも含みます。
- ワークスペース準備失敗に関する、運用者向けログ。

解消済みの実装差分:

- 以前の Codex runner 実装は `ephemeral: true` で app-server thread を作成していたため、
  thread が disk に materialize されず、後続の `threadId` による再開ができませんでした。Tasq は現在、
  永続 Codex thread を `ephemeral: false` で作成し、返された `thread_id` を永続化し、
  適格な非終端の再試行で `thread/resume` を使います。

未実装:

- 動的な `WORKFLOW.md` 再読み込み。
- すべての変数と filter の検査を伴う厳密なプロンプトレンダリング。
- トークンと rate limit の集計。
- stdio と websocket の Codex app-server transport の実行時選択。
- 実 Codex websocket app-server との結合検証。
- 任意の Symphony HTTP status/API surface 全体。

## Workspace Creation Strategy

Tasq はリポジトリのソースディレクトリからファイルをコピーするのではなく、`git worktree add` で
課題ごとの orchestrator ワークスペースを作成します。

理由:

- コーディングエージェントには、課題ごとのワークスペースが Git リポジトリルートである必要があります。
- `.git` なしでファイルをコピーすると、リポジトリ調査コマンドが別の Git ルートを観測し、編集が
  課題ワークスペースではなく親リポジトリを対象にする可能性があります。
- worktree は Git メタデータを維持しつつ、課題プロジェクトの `Project.Location` と設定された相対
  `workspace.root` 配下に決定的なワークスペースパスを保ちます。

`workspace.source` workflow field は意図的にサポートされません。Workspace manager が
相対 workspace-root suffix を解決できるように、`workspace.root` は orchestrator project の Git
リポジトリ内になければなりません。Tasq は割り当てられた課題ごとに `Issue.ProjectID` をローカル
issue-tracker API で解決し、同じ相対 suffix を使って参照先プロジェクトの location 配下に worktree
を作成します。例: `<Project.Location>/.worktrees/agents/issue-42`。

ワークスペースブランチは `agent/<workspace-key>` を使います。例: `agent/issue-42`。クリーンアップは
`git worktree remove --force` を使い、対応するローカルブランチを best-effort で削除します。

## Codex Thread Resume Lifecycle

Symphony は、1 回の worker run 内にある live Codex app-server thread に対する継続ターンを説明します。
Tasq はこのライフサイクルを拡張し、別々の worker run をまたいで適格な非終端作業を再開できるだけの
thread state を永続化します。

Tasq が以前の worker run を再開するときは、新しい app-server subprocess を起動し、永続化済み
`thread_id` を使って再接続し、同じワークスペース `cwd` を維持し、元の課題プロンプトではなく
継続用の指示を送ります。以前の app-server subprocess は課題の存続期間に紐づくプロセスとして
扱われません。Worker exit は常にそれを閉じます。

永続化された `thread_id` 値は、課題が非終端の間だけ再利用できます。終端課題のクリーンアップでは、
永続化済み thread/rollout state と orchestrator が所有する再開ポインターを含む、ワークスペーススコープの
コーディングエージェント artifact を削除します。同じ課題が後で reopen される、またはアクティブな作業として
再作成される場合、割り当ては古い thread state なしで開始します。

SPEC.md の以下のセクションと乖離します:

| Section | Symphony の前提 | Tasq の振る舞い |
| --- | --- | --- |
| §7.7, §8.1 | 終端クリーンアップは古いワークスペースディレクトリを中心に扱う | 終端クリーンアップは thread/rollout artifact も削除し、再開ポインターを無効化する |
| §10.2–10.3 | 継続状態は 1 回の worker run 内にある live app-server subprocess にスコープされる | Worker run 間の再試行と再開は新しい subprocess を起動し、永続化済み thread state を通じて再接続する |
| §14.3 | 再起動時の回復は、ワークスペースクリーンアップ後に適格な作業を再割り当てする | アクティブ課題は永続化済み Codex thread state を再開できる。終端課題は古い状態を再開しないようクリーンアップされる |
| §17.1, §17.6, §18 | 準拠確認はワークスペースクリーンアップと live-thread continuation を対象にする | Tasq は cross-worker resume と終端 thread/rollout cleanup も検証する |

## Workflow Path Selection

Symphony はプロセスレベルのワークフローパス選択モデルを定義しています。実行時は明示的な
ワークフローパスを受け取ることができ、指定がなければ現在のプロセス作業ディレクトリの
`WORKFLOW.md` を既定値とします。Tasq は Symphony の workflow-path flag を公開しません。これには
以前の `--workflow` flag 形式も含みます。

Tasq はワークフロー設定を orchestrator process 単位ではなくプロジェクト単位で解決します。orchestrator process の cwd は、割り当て済み課題のワークフローの振る舞いに対する既定のソースではありません。cwd は運用者コマンドとプロセス起動には引き続き関係しますが、課題の割り当ては課題に紐づくプロジェクトを使います。有効なワークフローの優先順位は [ワークフロー設定](../site/i18n/ja/docusaurus-plugin-content-docs/current/guides/workflow-configuration.md) を参照してください。

SPEC.md の以下のセクションと乖離します:

| Section | Symphony の前提 | Tasq の振る舞い |
| --- | --- | --- |
| §5.2, §6.1 | 明示的な実行時ワークフローパス。未指定時は cwd の `WORKFLOW.md` | `--workflow` によるパス選択はない。プロジェクトごとにワークフローを解決する |
| §17.7 | CLI は位置引数のワークフローパスを受け取り、`./WORKFLOW.md` に fallback する | Orchestrator CLI は全プロジェクト用の単一ワークフローファイルを選択しない |
| §18 | ワークフローパス選択は、明示的な実行時パスと cwd の既定値をサポートする | 有効なワークフローは課題の割り当て時に解決される |

## Project Deletion Cleanup

Symphony は project deletion API を定義していません。Tasq は issue-tracker API で project deletion を
実装し、削除対象 project の issues に紐づく orchestrator runtime records を best-effort で
cross-store cleanup します。

Tasq が選択した振る舞いは次のとおりです。

- issue-tracker は project が所有する issue IDs を読み取り、orchestrator runstore にそれらの issue IDs
  に紐づく `runner_events`、`workspace_setup_failures`、`workspace_metadata`、`runs` の削除を依頼し、
  その後 issue-tracker 側の project descendants を削除します。
- orchestrator runstore は `running` runs の確認と子孫削除を 1 つの SQLite transaction で行います。
  対象 run に `running` が 1 件でもある場合、delete は `409 Conflict` を返し、issue-tracker と
  orchestrator のどちらの records も削除しません。
- cleanup order は意図的に orchestrator-first です。issue IDs が cross-store join key だからです。
  orchestrator cleanup が成功した後に issue-tracker deletion が失敗しても、project deletion を再実行すれば
  orchestrator records の削除は冪等で、issue-tracker records はまだ削除できます。
- Tasq は cross-store lock を導入しません。running check の後、issue-tracker deletion の前に新しい run が
  作られる可能性は理論上あります。現在の orchestrator dispatch path は issue-tracker から eligible issues を
  読むため、issue-tracker deletion が commit されると将来の dispatch 対象となる durable issue は残りません。
  この狭い check-then-delete race は distributed transaction ではなく実装上の tradeoff として許容します。
- Project deletion は永続化された workspace metadata と setup failure records を削除しますが、
  workspace directories は削除しません。Workspace filesystem cleanup は workspace manager の通常の
  lifecycle が引き続き所有します。

## Multi-Project Orchestration

Symphony は 1 プロセスが 1 プロジェクトを担当する前提です（1 つの `WORKFLOW.md`、1 つの
`tracker.project_slug`、1 つの `workspace.root`）。Tasq は単一の orchestrator process で複数の
プロジェクトを扱います。

そのため Symphony モデルは、ワークフロー設定を orchestrator instance に対して選択された単一
ファイルとして扱います。Tasq はワークフロー設定をプロジェクトデータとして扱います。複数のプロジェクト
が独立したワークフローを持つことができ、orchestrator は特定の課題を割り当てるときにだけ
該当ワークフローを解決します。

Orchestrator 自体はプロジェクトを意識しません。単一の呼び出しでローカル issue-tracker から全プロジェクトの
適格な課題をポーリングし、同じ並行実行プールで割り当て、実行時状態（`claimed`、`running`、
`retry_attempts`）を課題 ID をキーとする flat map で管理します。

プロジェクト固有の振る舞いは、割り当て時に課題単位で解決されます。

- 課題ごとに Managed の作業ツリーを用意し、DB からプロンプトとフックを取得します。
- **ポーリング**: 単一の poll tick で全プロジェクトの候補を取得します。プロジェクトごとの
  `polling.interval_ms` はサポートされません。Orchestrator は 1 つのグローバル間隔を使います。
- DB の全体上限とプロジェクト上限を適用します。

SPEC.md の以下のセクションと乖離します:

| Section | Symphony の前提 | Tasq の振る舞い |
| --- | --- | --- |
| §5.1–5.2 | 1 プロセスに 1 つの `WORKFLOW.md` | 課題単位で DB 設定を解決 |
| §5.3.1 | `tracker.project_slug`（単数） | 使用しない。issue-tracker が全プロジェクトの課題を返す |
| §4.1.8, §8.3 | 実行時状態と並行数は暗黙的に単一プロジェクトにスコープされる | flat なグローバル状態。プロジェクトごとの分割なし |
| §8.1 | 1 つのワークフローからの 1 つの poll interval | 1 つのグローバルな poll interval。プロジェクトごとの interval は無視 |

## 課題ごとの Auto OK

Tasq は、ローカルの Issue Tracker に課題単位の Auto OK 設定と、永続化した 5 回の
返信上限を追加します。ON の課題が `blocked` になると、`ok` だけを送る 1 ターンの
再開を予約します。返信予約、回数、履歴、状態遷移は Issue Tracker が API 経由で
管理します。Symphony の実装依存の入力方針（§10.5）に対する任意設定の Tasq 独自拡張
であり、コマンド実行・ファイル変更の承認要求を自動承認する機能ではありません。
詳細は[課題ごとの Auto OK](../design/status.ja.md#課題ごとの-auto-ok)を参照してください。

## Compatibility Notes

Symphony がスケジューリングに関して "tracker" と言う箇所は、将来の設計で外部トラッカーアダプター
を明示的に追加しない限り、Tasq の orchestrator ではローカルの issue-tracker API と読み替えます。

Symphony が Linear 固有のクエリ意味論を説明している箇所は、ローカルの issue-tracker 境界が選択された
トラッカーアダプターである間、orchestrator には適用されない要件として扱います。

## Auto Merge によるレビュー中の再開

Tasq は [Auto Merge の明示的な依頼](../design/status.ja.md#issue-の-auto-merge) を受けた
review 課題を実行対象に加えます。Orchestrator の `/api/v1/issue-{id}/auto-merge` で
GET による状態確認と POST による開始・中止を受け付けます。再開時は専用プロンプトを使い、
GitHub の操作は Agent が行います。中止時は同じスレッドで結果の確認を一度だけ行います。

## 失敗報告（§11.5）

Tasq は tracker の契約に `report-failure` を追加します。dispatcher が失敗した操作と理由を報告し、
ローカルの tracker が課題をブロックするか判断して、状態遷移とコメントを同一トランザクションで保存します。
