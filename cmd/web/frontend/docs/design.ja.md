# Web フロントエンド設計

この文書は `cmd/web/frontend` 配下の React/Vite application における
frontend の責務境界と配置ルールを定義します。

目的は、routing、feature UI、app shell UI、汎用 UI primitive を分離することです。新しい code は、まず所有責務で置き場所を決め、その後に再利用範囲で粒度を決めます。

visual token と component styling convention は
[ui-design-system.ja.md](ui-design-system.ja.md) を参照してください。
ブラウザで確認しやすい visual reference は
[ui-design-system.html](ui-design-system.html) です。

## Routing

Route は `src/App.tsx` で `react-router-dom` を使って手動定義します。

`src/app/` tree は route entry file のためだけに使います。route file は route parameter を読み、layout hook を使い、route-level data loading を行い、feature component を render して構いません。`src/app/` 配下に `_components` directory は作りません。

scoped resource と detail page には path parameter を使います。

- `/dashboard` は全 project の issue を表示します。
- `/dashboard/dependencies` は全プロジェクトの依存関係を全体または連結グループ別に表示します。
- `/dashboard/table` は全 project の issue をページング付き table で表示します。
- `/dashboard/stats` は dashboard metrics と実行中 agent summary を表示します。
- `/projects/:projectKey/issues` は単一 project の issue を表示します。
- `/projects/:projectKey/table` は単一 project の issue をページング付き table で表示します。
- `/projects/:projectKey` は `/projects/:projectKey/issues` に redirect します。
- `/projects/:projectKey/settings` は project workflow settings を表示します。
- `/projects/:projectKey/artifacts` は成果物タブにプロジェクトの文書一覧を表示する。
- `/projects/:projectKey/artifacts/:documentId` は文書専用ページを表示する。パンくずリストから一覧へ戻り、プロジェクトの文書 API を通じてタイトルと Markdown 本文を編集できる。
- `/issues/:id` は issue detail page を表示します。

## Top-Level Directories

frontend code を追加または移動するときは、次の責務境界を使います。

```text
src/
  app/          route entry file のみ
  components/   app-shell component と domain-independent UI primitive
  features/     page-level component と domain-aware feature component
  lib/          API client、generated type、i18n、store、shared runtime helper
  mocks/        local/mock 実行用の MSW handler と fixture data
  stories/      Storybook 専用 fixture builder と helper
```

dependency direction は単純に保ちます。

- `src/app` は `components`、`features`、`lib` から import できます。
- `src/features` は `components` と `lib` から import できます。
- `src/components/ui` は domain-independent に保ちます。
- `src/components/layout` は app shell、navigation、modal slot、layout-level context を扱えます。

## Architecture Layers

frontend code の置き場所は次の layer として判断します。

```text
src/app
src/components
src/features/<name>/components
  Presentation layer

src/features/<name>/hooks
  Application-oriented layer
  UI state、use-case orchestration、view-model creation を担当する。

src/features/<name>/context
  Application-oriented layer
  feature-scoped state と provider を担当する。

src/features/<name>/api
  Repository / adapter layer
  feature から見た data access interface を提供する。
  実体は src/lib/api を wrap する。

src/lib/api
  Infrastructure layer
  Orval-generated client、HTTP、error handling、transport boundary を集約する。

src/lib/generated
  Generated infrastructure detail
  feature code から直接 import してはいけない。
```

React hooks は React に依存するため、それ自体を pure domain layer とは扱いません。hook 内の pure domain rule が大きくなる場合は、test しやすい framework-independent function、または feature-owned domain/model module へ切り出します。

## Component Shape

React component は 1 component につき 1 file にします。style を所有する component は次の形の directory に置きます。

```text
component-name/
  index.tsx
  index.module.css
  index.stories.tsx
```

component-specific style は `index.module.css` に置きます。component-specific test、story、helper type、小さな helper function は、その component の近くに置きます。

`types.ts`、`format.ts`、`rows.ts` のような shared non-component helper は、その feature または component group が所有する場合に component directory の近くへ置いて構いません。

## Route Entries

Route entry は `src/app/**/page.tsx` に置きます。

Route entry は薄く保ちます。Route entry が担当してよいことは次のとおりです。

- route parameter を読む。
- layout-level data hook を使う。
- route-specific data loading を行う。
- render する feature component を選ぶ。
- `Suspense` や route-level fallback behavior を提供する。

Route entry に reusable UI section、card、table、panel、domain presentation component を置きません。それらは対応する feature directory に置きます。

## Feature Components

Feature component は `src/features/<feature>/components/` に置きます。

Page-level view、domain-aware UI、props や behavior が product domain に結び付く component は feature directory に置きます。

現在の feature component group は次のとおりです。

```text
features/
  dashboard/
    api/
    hooks/
    context/
    components/
      dashboard-view/
  issues/
    api/
    hooks/
    context/
    components/
      board/
      card/
      conversation-page/
      issue-detail-page/
      issues-view/
  projects/
    api/
    hooks/
    context/
    components/
      workflow-settings-view/
  settings/
    api/
    hooks/
    context/
    components/
      settings-view/
```

各 feature domain は、責務がある場合に次の subdirectory を所有します。

- `components/` は page-level と domain-aware な React component 用。
- `hooks/` は feature-specific な state、effect、derived view-model hook 用。
- `context/` は feature-scoped provider と context value 用。
- `api/` は `src/lib/api` の上に置く feature-facing request wrapper 用。

template に合わせるためだけに空の subdirectory は作りません。`api`、`hooks`、`context` は、その feature に該当責務の code ができた時点で追加します。Feature page component はより小さな feature component を compose して構いません。view-model helper、test、story は同じ feature area に置きます。

API client は `src/lib/api` から使います。`src/lib/api` が `src/lib/generated` 配下の Orval-generated client を所有します。feature 内で endpoint client を手書きしてはいけません。また、feature code から generated client を直接 import してはいけません。Feature の `api/` module は `src/lib/api` の function を wrap し、feature-specific な名前、request composition、error mapping、view-model conversion を提供して構いませんが、HTTP contract 自体は generated かつ `src/lib/api` に集約された状態を保ちます。

### Feature Placement Policy

feature directory の判断基準は `code-react` の方針を基準にします。Atomic Design は補助観点であり、directory taxonomy にはしません。`atoms` と `molecules` は、domain language を持たず、visual style、variant、layout、interaction state、accessibility だけを表現できる場合に限り design-system layer に置きます。

次のいずれかに当てはまる component は `src/features/<feature>/components/` に置きます。

- issue、project、workflow、dashboard、settings の domain data を受け取る。
- props に status、priority、assignee、workflow、run、frontmatter などの domain term が入る。
- domain-specific display rule や許可される user action を表現する。
- 1 つの feature に属する page-level view または section である。
- generic UI primitive を組み合わせて product-specific experience を作る。

feature の state と rendering responsibility は分けます。

- route-level URL と loading concern は `src/app/**/page.tsx` に置く。
- feature view state と derived view model は feature の `hooks/`、または component-local な場合は owning component の近くに置く。
- feature-scoped provider は feature の `context/` に置く。
- feature-facing API adapter は feature の `api/` に置き、`src/lib/api` に委譲する。
- domain vocabulary を持たない reusable display-only UI は `src/components/ui` に置く。
- API client、generated type、i18n、store、runtime helper は `src/lib` に置く。

同じ component が 2 回使われたという理由だけで `src/components/ui` に昇格しません。feature 外で具体的な再利用があり、product-domain props や behavior なしに表現できる場合だけ昇格します。props が広すぎる、boolean が増える、呼び出し側にとって分かりにくい場合は feature-owned のままにし、domain-free な primitive だけを切り出します。

## Shared UI Components

Domain-independent な UI primitive は `src/components/ui/` に置きます。

issue、project、dashboard の domain concept を知らない再利用 UI はこの directory に置きます。例は次のとおりです。

```text
components/ui/
  badge/
  button/
  context-menu/
  icon-proxy/
  markdown/
  modal/
  pannel-message/
  switch/
  toast/
```

Shared Markdown rendering は複数 domain で使うため `components/ui/markdown/` が所有します。Shared modal rendering は generic portal slot を提供するため `components/ui/modal/` が所有します。

Domain-specific label、issue status transition、project workflow table、page-specific layout は `components/ui` に置きません。

## Layout Components

Application shell と global navigation component は `src/components/layout/` に置きます。

この directory は次を所有します。

- sidebar と header
- layout shell composition
- layout-level context と hook
- shell-level dialog の modal entry point
- default、issue detail、project layout などの route layout wrapper

Feature view は layout shell の中に render できますが、layout component が feature-specific presentation を所有しないようにします。

### テーマの責務

`src/components/layout/use-theme.ts` は、レイアウトのサイドバーにあるテーマ切替スイッチの
実行時のテーマ状態を所有し、解決した値を `html[data-theme]` に反映します。決定順序と
pre-mount/runtime の同期契約は [UI デザインシステム](ui-design-system.ja.md) を参照してください。

## Project Workflow Settings

Project workflow settings は `src/features/projects/components/workflow-settings-view/` 配下の feature component で表示します。

settings route は read-only で、`GET /api/v1/projects/{id}/workflow` から取得した同期済み `ProjectWorkflow` を表示します。frontend code で local `WORKFLOW.md` file を読んではいけません。

Workflow frontmatter は tree-friendly な table として表示します。Workflow body content は `src/components/ui/markdown` の shared Markdown renderer を使います。

## Storybook

`src/components/**/index.tsx` と `src/features/**/index.tsx` 配下のすべての React component は、対応する `index.stories.tsx` を持つ必要があります。

Storybook title は所有責務に合わせます。

- `src/components/ui` は `UI/...`
- `src/components/layout` は `Layout/...`
- `src/features/<feature>` は `Features/<Feature>/...`

Storybook 専用 fixture と builder は `src/stories/` に置きます。Production code から Storybook helper を import してはいけません。

Storybook static build output は `storybook-static/` に生成されますが、commit してはいけません。

## 単体開発時の Auto OK モック

`npm run dev:mock` の Tasq プロジェクトには、#3 が ON・2/5、#2 が5回到達で OFF、
#9 が再開失敗で OFF の3例を用意しています。対応する自動返信コメントも履歴に含めます。

MSW は、ON の課題が `blocked` になったときと、`blocked` のカードのプルダウンで Auto OK を ON にしたときに、
再開の受理を模擬します。自動返信コメントを履歴に記録し、回数を
加算して5回目に OFF にします。未解決の依存先がある返信は、サマリーの再取得で
依存関係の解消を確認してから再開します。`POST /api/v1/issues/{id}/auto-ok-result`
も実装し、送信開始・失敗・重複する結果通知を扱います。次の確認待ちは、課題を
PATCH で `blocked` にすると再現できます。単体開発では Codex を実行しません。

モックの状態はメモリ上にあり、ページの再読み込みで初期化されます。本番の永続化仕様は
変わりません。HTTP 経由の動作は `src/mocks/auto-ok.test.ts` で検証します。

[プルダウン内の Auto OK 設定](screenshots/auto-ok-mock-states.jpg) ·
[再有効化後の最初の返信が成功したプルダウン](screenshots/auto-ok-mock-resumed.jpg)

## optional orchestrator モック

レイアウトは `GET /orchestrator/health` を polling し、接続先 orchestrator が `{ "status": "ok" }` を返すまで安全側に倒します。課題 CRUD、コメント、変更要求、明示的な状態更新、Auto OK は tracker のデータ契約であり、orchestrator health によって変化しません。Auto OK と thread copy、run、conversation を含む実行用 UI 操作は health の利用可能な間だけ表示され、停止時には再び隠れます。

## プロジェクト別の Agent タスク

「Agent タスク」の一覧は `/projects/:projectKey/tasks` で開きます。末尾に
`/new` を付けると新規登録、`/:taskId` を付けると編集画面になります。
ルートでプロジェクトキーを数値 ID に変換し、プロジェクトまたはタスクを
切り替えるとフォームを初期化します。

Web の起動時に Agent サービスのポートを `-agent-url http://127.0.0.1:<port>`
で指定します。Web は `/agent` を取り除いて API リクエストを転送します。
未指定の場合は 503 を返します。Vite も同じ接頭辞のリクエストを Web に転送します。

「今すぐ開始」は保存時点の日時を送信します。日時指定にはブラウザーの現地時間、
定期実行には Agent の現地時間で数値の Cron 式（5 項目）を使います。次回予定は
サービスが計算し、画面では参照のみ可能です。完了したタスクは「定期実行」を選び、
Cron を入力し、有効にして保存すると定期化できます。削除すると実行履歴もすべて
消えます。実行中は削除できません。

`npm run dev:mock` では再読み込みまで変更が残ります。モックでは定期実行の次回予定に
開始の 1 日後を例示し、Cron の計算やタスクの実行は行いません。

### 実行操作と履歴

「保存済みの内容で実行」を押すと、タスクが実行待ちになります。変更を反映するには
先に保存してください。有効なタスクで、実行待ちでも実行中でもない場合に手動実行できます。
直近の予定がスキップされていても、取消の対象は実行待ちまたは実行中の処理です。
セッションは確認後にリセットできます。実行待ちでもリセットできますが、実行中はできません。
リセットすると次の実行から新しい会話が始まり、過去の実行履歴は残ります。

履歴の各行を開くと、開始・終了日時（現地時間）、実行時の指示、最終回答、エラーを
確認できます。値がない欄は「—」で表示します。スキップした場合は理由を表示し、
実行時の指示は空欄になります。これらの情報は履歴一覧の応答に含まれています。
実行待ちと実行中は 3 秒ごとに更新します。エラー時は「更新」でタスクと履歴を再取得できます。
競合時は自動で再取得します。モックでは手動実行を取り消すまで実行待ちが続きます。
