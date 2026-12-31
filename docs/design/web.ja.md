# Web UI 設計

Web UI は、`cmd/web` から配信される Vite + React + TypeScript の single-page app です。Go サーバーは本番ビルドを埋め込み、SPA fallback route を配信し、API 呼び出しをプロキシします。

## Agent UI

Agent は `cmd/web/frontend/apps/agent/dist` を組み込み、管理 API と同じ
ループバックアドレスで配信します。ポートが既定値と異なる場合があるため、
起動時に記録された Agent のアドレスを開きます。Issue Tracker Web を
停止していても画面を開けます。

トップ（`/`）とタスク詳細（`/projects/:projectId/tasks/:taskId`）は
直接アクセスと再読み込みに対応します。両 ID は正の十進整数です。
管理 API は同一オリジンの `/api/v1/` を使います。欠損アセットや未知の
API は 404 を返します。

Go の全パッケージをテストする前に `cmd/web/frontend` で `npm ci` と
`npm run build:apps` を実行します。Agent 単体の検証には依存のインストール後に
`npm test -w @tasq/agent` と `npm run build -w @tasq/agent` を使います。

## サービスの切り替え

サイドバー下部の「Agent」または「Issue Tracker」を押すと、同じタブでプロジェクトの Issues と
Tasks（`/?project=<id>`）を往復できます。未選択時はダッシュボードと
すべてのタスクを往復します。選択中のプロジェクトを特定できない間は切り替えられません。

サービスの一括起動時は代替ポートも含め、ブラウザで使う相手のオリジンを
Web の `-agent-url` と Agent の `-web-url` に渡します。個別起動時は
両方を指定し、設定したオリジンで開きます。相手が未設定でも現在の画面は使えます。

ボタンを押すと、ブラウザは同一オリジンの `GET /ui/peer` から
接続先を取得し、相手の `GET /ui/health` でサービス名を確認します。
設定した相手からのクロスオリジン読み取りは、この疎通確認だけに許可します。
接続先が `127.0.0.1` の場合、スキームとポートが一致する `localhost` からの疎通確認も許可します。
`localhost` で開いた場合は、切り替え後も `localhost` を使います。
確認には認証情報を送らず、2.5 秒で打ち切ります。確認に失敗すると現在の画面に留まります。
同じボタンを押すと再試行できます。

## Routes

ユーザー向けビューは React Router のルートで分割します。

- `/dashboard`
- `/dashboard/table`
- `/dashboard/dependencies`
- `/dashboard/stats`
- `/projects/:projectKey`
- `/projects/:projectKey/issues`
- `/projects/:projectKey/table`
- `/projects/:projectKey/dependencies`
- `/projects/:projectKey/settings`
- `/issues/:id`
- `/settings`

root `/` route は `/dashboard` にリダイレクトします。
project detail root `/projects/:projectKey` は `/projects/:projectKey/issues` にリダイレクトします。
dashboard page は固定で 3 つのタブを持ちます。

- `board`: 全 project の issue board を表示します。
- `table`: 全 project の issue をページング付き table で表示します。
- `dependencies` は全体またはグループ別に依存関係を表示します。

`/dashboard/stats` には URL から直接アクセスできます。

プロジェクトの詳細ページには次のタブがあります。

- `issues`: 選択したプロジェクトに絞り込んだ既存の課題ボードを表示します。
- `table`: 選択したプロジェクトに絞り込んだページング付き issue table を表示します。
- `dependencies`は選択したプロジェクト内の課題の依存関係を全体または連結グループ別に表示します。
- `settings`: 選択したプロジェクトの同期済み `WORKFLOW.md` を読み取り専用データとして表示します。

project settings tab は、既存の issue-tracker エンドポイント `GET /api/v1/projects/{id}/workflow` から読み込みます。`ProjectWorkflow.body` はサニタイズ済み Markdown として表示し、`ProjectWorkflow.frontmatter` は再帰的な key-value tree として表示し、`ProjectWorkflow.updatedAt` は同期時刻として表示します。フロントエンドコードからローカルの `WORKFLOW.md` ファイルを直接読んではいけません。編集用コントロールも表示しません。

## Rendering Model

Web UI は完全にブラウザ上で動作します。ブラウザ状態、API 呼び出し、ルーティング、翻訳に関する責務は `cmd/web/frontend/apps/issue-tracker/src` 配下の React コードに置きます。

Go サーバーの責務は次のとおりです。

- `go:embed` で `cmd/web/frontend/apps/issue-tracker/dist` を配信する。
- non-API SPA route に `index.html` を返す。
- `/tracker/*` を issue-tracker にプロキシする。
- `/orchestrator/*` を orchestrator にプロキシする。

`cmd/web` に server-rendered UI behavior を追加しないでください。実行時設定が必要な場合は、ビルド時のブラウザ環境変数よりも、明示的な Go flag やプロキシパスを優先します。

## デスクトップ通知

`/settings` でデスクトップ通知をオンにし、ブラウザで通知を許可します。
初期値はオフです。設定はオリジンごとにローカルストレージに保存します。
Notifications API と Web Locks API に対応したブラウザで、HTTPS または localhost を使ってください。

初回の取得結果を基準に、以降のポーリングで全プロジェクトの Issue の状態を比較します。
同じオリジンのタブ間で最新の状態を共有し、いずれかの Tasq タブにフォーカスがある間は通知を抑制します。
`review` または `blocked` への遷移を通知し、クリックすると該当 Issue を開きます。
一度に複数件を検知した場合は、状態別の件数をまとめて通知し、クリックすると `/dashboard` を開きます。
バックグラウンドではポーリングが遅れる場合があります。すべてのタブを閉じると通知は停止します。

## API Client

issue-tracker API client は `docs/openapi/issue-tracker.yml` から Orval で生成します。
orchestrator API client は `docs/openapi/orchestrator.yml` から Orval で生成します。

どちらかの OpenAPI definition を変更した場合は、`cmd/web/frontend` から generator を実行します。

```sh
npm run generate:api
```

生成ファイルは `cmd/web/frontend/apps/issue-tracker/src/lib/generated` 配下に置き、手動編集してはいけません。ルート向けコードは、生成された operation を直接必要とする場合を除き、API 型を `cmd/web/frontend/apps/issue-tracker/src/lib/types.ts` 経由で import します。

## Frontend Ownership

フロントエンドコンポーネントの配置と directory shape のルールは
[Frontend Design](../../cmd/web/frontend/docs/design.ja.md) で管理します。
frontend UI を追加または移動するときは、その文書に従ってください。

## Internationalization

Web UI は表示文字列に `react-i18next` を使います。

対応言語:

- Japanese (`ja`)
- English (`en`)

ユーザーに表示する UI text は `cmd/web/frontend/apps/issue-tracker/src/lib/i18n.ts` に置きます。コンポーネントは hard-coded display string ではなく、`useTranslation()` で翻訳済みテキストを表示します。ユーザーが入力した課題本文、API identifier、route path segment は翻訳しないままで構いません。

## Artifact リンク

課題カードは、課題に `pull_request` Artifact がある場合に限り、コンテキストメニューに `Open pull request` を表示します。課題詳細のサイドバーも、その Artifact がある場合に限り、`Artifacts` セクションと `Pull request` リンクを表示します。Artifact がない場合は、空のセクション、プレースホルダー、編集コントロールを表示しません。

どちらのリンクも opener を渡さずに外部 URL を新しいタブで開きます。Artifact の作成、更新、削除は CLI と API で行い、Web UI では表示のみを提供します。

## テーマとトークン

テーマ解決、カラートークン、styling convention は
[UI デザインシステム](../../cmd/web/frontend/docs/ui-design-system.ja.md) で管理します。

## Styling

フロントエンドはコンポーネントとページのスタイルに CSS Modules を使います。

`cmd/web/frontend/packages/ui/src/globals.css` はグローバルトークンと基本要素のリセットに限定します。機能固有のスタイルは、その markup を所有するコンポーネントの隣に置きます。

ライトテーマのトークンは `:root` に定義し、`[data-theme="dark"]` では色と shadow の
トークン値を上書きします。コンポーネントは、アクティブテーマで分岐したりテーマ専用の色の
固定値を追加したりせず、意味的な CSS 変数を引き続き参照します。

完全なグローバルカラートークンは
[UI デザインシステム](../../cmd/web/frontend/docs/ui-design-system.ja.md) を参照してください。

Examples:

- `cmd/web/frontend/apps/issue-tracker/src/components/layout/index.module.css`
- `cmd/web/frontend/apps/issue-tracker/src/features/issues/components/issues-view/index.module.css`

機能固有の class selector を `cmd/web/frontend/packages/ui/src/globals.css` に追加しないでください。
