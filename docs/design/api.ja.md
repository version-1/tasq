# Tasq API

この文書では、Issue Tracker API の動作と所有範囲を説明します。パス、HTTP メソッド、パラメーター、スキーマの正式な仕様は [Issue Tracker の OpenAPI 文書](../openapi/issue-tracker.yml)です。コンポーネントの所有範囲については [architecture.ja.md](architecture.ja.md)、ローカルでの運用と検証については [operations.ja.md](operations.ja.md)を参照してください。

## 契約

Issue Tracker は、Tasq が利用者向けに公開する API です。JSON の成功レスポンスは `{ "data": ..., "meta": {} }`、エラーレスポンスは `{ "error": { "code": "...", "message": "..." }, "meta": {} }` の形式です。

API を変更するときは、[development.ja.md](../development.ja.md)の手順に従って OpenAPI 文書と生成済みクライアントを更新します。この文書では、個々のスキーマ定義から切り離して説明した方が理解しやすい、エンドポイント横断の動作を扱います。

## プロジェクト

すべての課題は、必ず1つのプロジェクトに所属します。プロジェクトのレスポンスには数値 ID とキーの両方が含まれますが、コマンドでは通常、プロジェクトキーを指定します。

Managed 登録は SSH または HTTPS の `remote` と任意の `base` を受け取り、`pending` と `operation=clone` を返します。配信キューには `ready` のプロジェクトだけが入り、旧ワーカーは Managed 登録を処理しません。`includeArchived=true` を一覧取得に付けると archived と deleting も取得できます。

`POST /api/v1/projects/{id}/operations` に `action` と現在の `revision` を送ります。不正な遷移と古い revision は 409 です。ワーカーは `claim` で要求を取得し、clone は cloning に進みます。`complete` で ready、`fail` で failed となり、機密情報を除いた `failureReason` が必要です。`retry` は pending に戻します。ready からの `sync` は成否にかかわらず ready を維持します。未取得の pending、ready、failed は `archive` でき、`restore` は pending に戻します。archived からの `purge` は安全確認後の claim で deleting に進み、失敗時は archived に戻ります。実際の削除は後続実装です。Managed 登録の直接 DELETE は 409 です。

旧形式では、`DELETE /api/v1/projects/{id}` は、プロジェクトと、そのプロジェクトが所有する次の Issue Tracker データを削除します。

- 課題と、その課題を参照する依存関係
- コメントと変更依頼
- 添付ファイルのレコードと `$TQ_HOME/system/data/attachments` 以下のファイル
- 保存済みのプロジェクト別ワークフロー上書き

他プロジェクトの課題から文書へのリンクがある場合、削除は同じトランザクション内で拒否され、削除済み ID も残りません。

プロジェクト削除と同じトランザクションで、Issue Tracker は削除済みの課題 ID を記録します。オーケストレーターは起動時と各ポーリング時にローカルの課題 ID を分割して `POST /api/v1/issues/deleted` に渡します。削除を確認できた課題の実行、ランナーイベント、ワークスペースのメタデータ、準備の失敗記録を削除します。停止中や処理失敗時の分は次回以降に再試行します。再照会できるように削除済み ID は保持します。

両サービスはファイルロックが使える同じ `$TQ_HOME/system` を共有する必要があります。ディスパッチャーは実行前の再確認から実行完了までプロジェクトの共有ロックを保持します。削除には排他ロックが必要で、使用中は `projects.delete.running_runs` を伴う `409 Conflict` を返します。`project.location` のディレクトリやワークツリーは変更しません。

## 課題と依存関係

`POST /api/v1/issues` では `projectId` が必須です。任意の `dependency_ids` を指定すると、作成と同じ操作で初期の依存関係を設定できます。省略するか空配列を渡すと、依存関係のない課題を作成します。

```json
{
  "projectId": 1,
  "title": "Document create dependencies",
  "description": "Update API and schema docs.",
  "status": "ready",
  "priority": "normal",
  "assignee": "docs",
  "dependency_ids": [12, 18]
}
```

`PATCH /api/v1/issues/{id}` で `dependency_ids` を指定した場合は、依存関係全体を置き換えます。このフィールドを省略すると既存の依存関係を維持し、空配列を渡すとすべて削除します。作成と更新のどちらでも、存在しない課題への依存、自分自身への依存、ID の重複、依存関係の循環を拒否します。

課題のレスポンスには `projectId`、`projectKey`、`dependency_ids`、`artifacts` が含まれます。依存関係と Artifact の一覧は必須配列であり、空の場合は `[]` です。Artifact は `type` 昇順で返します。

### Artifact

`PUT /api/v1/issues/{issue_id}/artifacts/{type}` は、課題と type に対応する Artifact を 1 件作成または更新します。リクエスト本文には `data_value` のみを指定し、`data_type` はサーバーが決定します。作成・更新ともに、Artifact の公開フィールドである `type`、`data_type`、`data_value` を含む `200` を返します。

`DELETE /api/v1/issues/{issue_id}/artifacts/{type}` は Artifact を削除し、本文のない `204` を返します。課題または Artifact が存在しない場合は `404`、未対応の type、不正な本文、不正な URL は `400` です。

初期対応の type は `pull_request` で、`data_type` は `url` です。URL は前後の空白を除去してから検証します。host を持つ絶対 `http` / `https` URL であること、userinfo を含まないこと、UTF-8 で 4,096 bytes 以下であることが必要です。空白除去以外に API が URL を正規化することはありません。

### Document Artifact

Markdown の文書 artifact は課題ではなくプロジェクトが所有します。`type` は `reference_document` または `work_report`、`title` は 500 bytes 以下の空でない UTF-8 文字列、`body` は 100,000 bytes 以下の空でない UTF-8 Markdown です。プロジェクトは課題と関連しない artifact も作成できます。

`POST` と `GET /api/v1/projects/{project_id}/artifacts/documents` で artifact を作成・一覧取得します。`GET`、`PATCH`、`DELETE /api/v1/projects/{project_id}/artifacts/documents/{document_id}` で 1 件を取得・更新・削除します。一覧には本文を含めず、個別取得は保存済みの Markdown をそのまま返します。`PATCH` では省略したフィールドを維持します。関連が残る artifact の `DELETE` は `409` になります。

`POST` と `DELETE /api/v1/projects/{project_id}/artifacts/documents/{document_id}/links/issues/{issue_id}` で課題との関連を追加・解除します。関連テーブルは polymorphic で、初期対応する対象種別は `issue` です。1 つの artifact は別プロジェクトの課題を含む複数の課題に関連でき、それらは同じ本文を共有します。課題を削除しても、その課題への関連だけが削除されます。

課題配下の route は互換性のために残ります。課題 route からの作成は、プロジェクト所有の artifact を作成し、その課題へ関連します。読み取りはその課題に関連している文書だけで成功します。別プロジェクトが所有する artifact の更新は課題 route から拒否されるため、所有プロジェクトの route を使用します。

現在のサービスには認証・認可 middleware がありません。所有プロジェクトの route は将来のポリシー層の所有境界を保ちますが、別プロジェクトの課題との関連はアクセス権を与えません。

### 一覧と検索

`GET /api/v1/issues` では、`states`、`project_id`、`project_ids`、`priorities`、`assignee`、`search`、`limit`、`offset`、`sort_by`、`sort_direction` を使用できます。

- プロジェクトの絞り込みを省略すると、すべてのプロジェクトの課題を取得します。
- `project_id` は1つのプロジェクトを選択し、`project_ids` はカンマ区切りで複数指定できます。
- `priorities` は優先度をカンマ区切りで指定します。
- `search` は課題 ID との完全一致、またはタイトルとの大文字・小文字を区別しない部分一致です。数字だけの検索文字列は、どちらにも一致する可能性があります。
- 空または空白だけの `search` は無視します。
- 検索と絞り込みを適用してから、並べ替えとページ分割を行います。
- `sort_by` には `id`、`priority`、`created_at`、`updated_at`、`sort_direction` には `asc` または `desc` を指定できます。

## キューとサマリー

`GET /api/v1/queue` は、実行準備ができた課題を `queued` と `pending` の配列に分けます。

- `queued` は、処理を妨げる依存関係がない課題です。
- `pending` は、処理を妨げる依存関係が1つ以上ある課題で、`blocked_dependency_ids` を含みます。

依存先の状態が `done`、`cancelled`、`duplicate` の場合は解決済みとして扱い、それ以外は処理を妨げます。どちらの配列も優先度順（`urgent`、`high`、`normal`、`low`）、同じ優先度では課題 ID の昇順に並びます。課題一覧と同じ `project_id` による絞り込みを使用できます。

`GET /api/v1/summary` は、ボード表示用の情報を返します。各課題のサマリーには、キューでの位置づけを示す `queueStatus` が含まれます。

| `queueStatus` | 意味 |
|---|---|
| `backlog` | 課題の状態が `backlog`。 |
| `pending` | 課題は `ready` だが、処理を妨げる依存関係がある。 |
| `queued` | 課題は `ready` で、処理を妨げる依存関係がない。 |
| `processing` | 課題の状態が `in_progress`。 |
| `completed` | 課題の状態が `done`。 |
| `inactive` | `review`、`blocked`、`failed`、`cancelled`、`duplicate` など、キューの処理対象外。 |

状態の定義と遷移については [status.ja.md](status.ja.md)を参照してください。

## コメントと変更依頼

コメントは議論を記録します。変更依頼は、利用者やレビュアーが追加で求める作業を表し、ワークフロー上の状態を持ちます。

どの種類のコメントでも、必須の `body` に加えて任意の Markdown 文字列 `details` を投稿できます。作成時の応答、`GET /api/v1/comments/{id}`、一覧では、詳細が空または未指定の場合に `details` を省略します。本文を更新しても詳細は変わりません。

コメント一覧は、既存の forward 契約を既定値として維持します。`cursor` より大きい ID のコメントを時系列順で返します。`direction=backward` を指定すると、`cursor` より小さい ID のコメントを新しい順で返します。backward 方向で cursor にゼロを指定した場合は最新ページを取得します。時系列順かつ最新コメントを末尾に表示するクライアントは、backward ページ内の順序を反転して先頭へ追加します。

課題に変更依頼を作成すると、状態は `open` になります。`open` の変更依頼は、内容を編集するか `in_progress` に移行できます。`in_progress` の変更依頼は、解決済みまたは取り消しにできます。許可する遷移は次のとおりです。

- `open -> in_progress`
- `open -> canceled`
- `in_progress -> resolved`
- `in_progress -> canceled`

`resolved` と `canceled` の変更依頼は変更できません。取り消しには `POST /api/v1/change-requests/{id}/cancel` を使用し、物理削除のエンドポイントは提供しません。

オーケストレーターが過去の実行を持つ課題の作業を継続するときは、`open` の変更依頼を古い順に最大20件取得し、対象を `in_progress` に移して Codex の継続指示へ加えます。継続指示では、対応した変更依頼に `resolvedByRunId` を設定し、結果コメントがある場合は `resultCommentId` も設定して `resolved` にするようエージェントへ求めます。

## 添付ファイル

添付ファイルのアップロードには、`entity_type`、`entity_id`、`file` を含む multipart form data を使用します。PNG、JPEG、GIF、WebP 形式の画像を5 MiBまでアップロードできます。

ファイル本体は `$TQ_HOME/system/data/attachments` 以下に保存し、SQLite にはメタデータと相対パスを保存します。課題の説明とコメントでは、`![screenshot](attachment://att_...)` のような Markdown で画像を参照します。

## CLI からの利用

通常の課題、Artifact、コメント、プロジェクト、ワークフロー操作には、型付きの `tq` コマンドを使用します。必要な Issue Tracker 操作が型付きコマンドにない場合に限り、許可リストで制限された `tq api` を使用します。

生の API コマンドは、HTTP メソッドとルートの独自の許可リストを持ち、閉じた状態を既定とします。OpenAPI にルートを追加しても自動では公開しません。また、multipart リクエストの組み立てに対応していないため、`POST /api/v1/attachments` を一時的に除外しています。構文、入力検証、出力、終了ステータスについては、[CLI リファレンス](../site/i18n/ja/docusaurus-plugin-content-docs/current/reference/cli-reference.md#api-直接実行コマンド)を参照してください。

## オーケストレーター調査 API

オーケストレーターは、`--port` または `server.port` で有効にした場合に、実行時の調査に使う別のループバック HTTP API を公開できます。この API は Issue Tracker API には含まれません。課題の実行時詳細には過去の実行サマリーが含まれ、Codex app-server のスレッドを永続化した後は、各実行に `thread_id` が含まれる場合があります。

## 課題のアクション

`POST /api/v1/issues/{id}/actions/{action}` または `tq issue <action> <id>` を使います。
次のアクションは本文を受け付けません。現在の状態から遷移できない場合は 409 を返します。
PATCH による直接編集と既存のステータス変更コマンドも引き続き使えます。

| アクション | 遷移元 | 遷移先 |
| --- | --- | --- |
| `start` | ready, blocked | in_progress |
| `submit-review` | in_progress | review |
| `approve` | review | done |
| `reopen` | blocked, failed, cancelled, done, review | ready |

`report-failure` には `{"operation_id":"attempt-1","reason":"timeout"}` を送信します。
CLI では `tq issue report-failure <id> <operation-id> <reason>` を使います。
通常は ready と in_progress を blocked にし、Auto OK の設定を適用します。
GitHub PR の `merge_url` を指定した場合は review で予約が一致するか解除済みのときだけ
blocked にし、Auto OK を無効にします。ステータス、ブロッカーコメント、操作 ID は
同一トランザクションで保存します。状態が対象外でも操作 ID を記録します。
同じ課題に同じ ID を再送すると、再適用せず現在の課題を返します。試行ごとに新しい ID を使ってください。
