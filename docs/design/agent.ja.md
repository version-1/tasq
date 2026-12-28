# Agent の管理と実行

独立サービスの `agent` は、専用 SQLite、スケジューラ、
ローカル管理 HTTP、共有の Codex app-server を管理する。Project と課題は
Issue Tracker が管理し、Symphony の処理と実行履歴は従来どおり Orchestrator が管理する。
Web と利用者向け CLI は Project キーを数値 ID に解決し、
[Agent の OpenAPI 契約](../openapi/agent.yml) に従う。他サービスから Agent のテーブルは参照しない。

AI のツールは固定の `tq`（開発時は `tqdev`）に構造化した入力を渡す。
所属 Project を注入し、対象と関連先の ID がすべて同じ Project に属することを確認する。
許可するのは Project の参照、課題の参照・作成・編集、コメントの参照・投稿に限る。
所属を確認できない場合は拒否する。管理 HTTP、Agent 管理コマンド、raw API、
任意の引数やファイル、接続先の変更、削除、設定変更は提供しない。

## サービスの起動

開発時は移行と起動で同じ `TQ_HOME` を使う。`codex` に PATH を通し、
Agent を起動するユーザーで `codex login status` を確認する。
次の例の `/absolute/bin` には `tqdev` があるディレクトリを指定する。

```sh
tqdev migrate agent
go run -ldflags="-X github.com/version-1/tasq/internal/config.defaultHomeProfile=dev" ./cmd/agent -bin-dir /absolute/bin
```

| フラグ | 既定値 | 指定条件 |
| --- | --- | --- |
| `-addr` | `127.0.0.1:37654` | ループバック IP と 0 以外のポート |
| `-tracker-url` | `http://127.0.0.1:37651` | 認証情報を含まない HTTP(S) オリジン |
| `-bin-dir` | agent 実行ファイルのディレクトリ | ビルド設定に対応する CLI があるディレクトリの絶対パス |
| `-limit` | `10` | 同時実行する Run の上限を正の整数で指定 |
| `-timeout` | `30m` | 1 ターンの制限時間を Go の期間表記で指定。正の値のみ |
| `-model` | Codex の設定 | 半角英数字で始まり、以降は半角英数字、ピリオド、下線、ハイフンのみ |
| `-reasoning-effort` | Codex の設定 | `none`、`minimal`、`low`、`medium`、`high`、`xhigh` |

管理クライアントには `TQ_AGENT_URL=http://127.0.0.1:37654` を設定する。
サービスは `system/data/agent.sqlite.lock` のロックとポートを確保してから復旧し、
復旧後にリクエストを受け付ける。共有の app-server は必要になった時点で起動する。
Project の確認は 5 秒で打ち切り、CLI が失敗した場合はデータを変更せず 500 を返す。
SIGINT または SIGTERM を受けると受付を停止し、ターンを中断して子プロセスの終了を待つ。

## AI ツールの権限

サービス側で Task の所属 Project ID、CLI ディレクトリの絶対パス、接続先 URL、
開発モードを `tools.New` に渡して固定する。`Execute` には階層のない JSON オブジェクトを
渡し、必須の `operation` で次の操作を一つ選ぶ。

| 操作 | 受け付ける項目 | 対象の制限 |
| --- | --- | --- |
| `project.get` | なし | 所属先の ID、キー、名前、説明だけを返す |
| `issue.list` | なし | 所属先のキーを注入し、全件と依存先を確認する |
| `issue.get` | `issueId` | 課題と直接の依存先を確認する |
| `issue.create` | 必須の `title` と任意の課題項目 | 所属先のキーを注入し、依存先を確認する |
| `issue.update` | `issueId` と一つ以上の課題項目 | 対象と変更前後の依存先を確認する |
| `comment.list` | `issueId` | 課題と各コメントの親を確認する |
| `comment.add` | `issueId`、`body`、任意の `type` | 課題を確認し、投稿者を `codex` に固定する |

課題項目は `title`、`description`、`status`、`priority`、`assignee`、`dependency_ids`。
編集時に空配列を渡すと依存先をすべて解除する。重複項目、未知の項目、null は起動前に
拒否する。Project 一覧は内部で所属先のキーを解決するために使い、呼び出し元には返さない。
各フラグと値は一つの引数にまとめ、子プロセスの診断情報は破棄する。書き込み後に
検証が失敗した場合は、再試行の前にトラッカーの状態を確認する。

課題の作成中は Project キーを変更しない。CLI は作成直前にキーを再解決する。
2 回の照合の間に管理者がキーを別の Project に付け替えると、実行側で応答を
拒否しても書き込みは取り消せない。この競合を防ぐには、CLI が送信前に
解決結果と期待する数値 Project ID の一致を確認する必要がある。

`go test -race ./internal/agent/tools -args -tqdev-dir=/absolute/bin` で
`tqdev` のあるディレクトリを指定すると、ループバック上の一時トラッカーで
2 Project の隔離を検証できる。省略時は偽 CLI を使うテストだけを実行する。

## 所属とリクエスト

1 Project に複数の Task を登録できる。Task 1 件、専用の Agent 1 件、
`thread_id` が null の永続 Session 1 件を同じトランザクションで作成する。
Project ID はパスで固定する。各 Run はその Task に属する。
すべての親 ID で検索範囲を絞り、対象が存在しない場合や所属が違う場合は 404 を返す。
入力や ID の形式が不正なら変更前に 400 を返す。409 の場合は状態を再取得する。

以下は `/api/v1/projects/1/tasks` を基点に Task 7 と Run 10 を操作する例。
応答は JSON を直接返す。本文全体は各スキーマの例を参照する。

| リクエスト | 処理と応答 |
| --- | --- |
| POST 基点 | `{"name":"Report","instruction":"Summarize issues","repeat":false}` → 201 Task |
| GET 基点 / GET `/7` | 200 Task の配列 / Task |
| PUT `/7` | ReplaceTask の例のように書き込み可能な全項目を置換 → 200 Task |
| POST `/7/runs` | 202 ID を含む待機中の Run |
| POST `/7/runs/10/cancel` | 200 取消済みの Run または 409 `run_finished` |
| POST `/7/session/reset` | 200 スレッド ID が null の Task |
| GET `/7/runs` / GET `/7/runs/10` | 200 ID 降順の Run の配列 / 保存済みの出力を含む Run |
| DELETE `/7` | 204 本文なし。Agent、Session、全 Run も一括削除 |

## 予定の計算

指示文の改行を保つ。作成時の既定値は `enabled` が true、`started_at` が現在日時。
日時にはオフセット付き RFC 3339 を使い、文字列 `now` は拒否する。
`scheduled_at` を更新できるのはサービスだけとする。

- 単発（`repeat=false`）は `cron_formula` を省く。初回予定は `started_at` と等しい。
  予定をキューに入れた時点または見送った時点で消化し、実行に失敗しても戻さない。
- 定期（`repeat=true`）はサービスの現地時刻で数値の5項目の Cron を必須とする。
  分 0–59、時 0–23、日 1–31、月 1–12、曜日 0–6（日曜 0）の順で、
  リスト、昇順の範囲、ワイルドカード、正の間隔を検証し、不正な範囲は保存前に拒否する。
  開始日時以降で最初に一致する日時を採用する。14時30分に登録した
  `0 9 * * *` の初回は翌朝9時。処理後は現在より後の一致へ進める。
  夏時間の切り替えをまたぐ比較には実際の時点を使う。
- 無効時は次回予定を空にし、手動実行には 409 `task_disabled` を返す。
  再有効化時は未消化の単発日時または次の Cron 一致日時を使う。
  開始日時や繰り返し条件の変更で予定を再計算する。他の編集では消化状態を保つ。
  手動実行では予定を変更しない。
- 待機・実行中は Task の状態を `queued`・`running` とし、`active_run_id` を返す。
  それ以外は消化済みの単発を `completed`、残りを `idle` とする。
  完了した単発も手動で再実行でき、定期にも変更できる。

### 保存前のプレビュー

`/api/v1/projects/{project_id}/tasks/schedule-preview` に
`{"repeat":true,"cron_formula":"0 9 * * *"}` または `{"repeat":false}`
を POST します。`started_at` は省略できます。有効な Task を新規作成する場合の
開始日時 `started_at` と初回予定 `scheduled_at` が返ります。作成時にこの
`started_at` を指定すると、同じ基準日時で保存できます。試算で DB やキューは変化しません。

予定の表示には、実行予定日時における Agent の `utc_offset_seconds`（UTC より東を正とする秒数）
と `time_zone`（地域名または現地のタイムゾーンの略称）を使います。
単発の `scheduled_at` には入力時の時差が残ることがあります。
HTTP 400 では日時の誤りを `invalid_started_at`、Cron の誤りを `invalid_cron_formula`、
本文の形式の誤りを `invalid_input` で区別します。

### 実行予定の計算

`internal/agent/schedule` に現在日時とサービスのタイムゾーンを渡す。
単発では秒未満の精度を保つ。Cron は毎分ちょうどに判定する。
分に `5/15` を指定すると、5分、20分、35分、50分が該当する。
日と曜日の両方に条件がある場合は、どちらかに一致すればよい。
一方を `*` または `*/1` にすると、もう一方の条件だけで判定する。

時計が進んで存在しなくなる現地時刻は飛ばす。時計が戻って同じ時刻が
2回現れる場合は、実際に訪れる順に両方を候補にする。処理後は現在日時までの
候補をすべて飛ばす。たとえば、1回目の1時30分を過ぎて2回目の1時30分より
前に処理が終われば、2回目は引き続き候補になる。

2096年から2104年まで閏日が来ない場合も扱えるよう、8年後の同時刻までを
含めて探索する。2月31日など、この期間に一致する日時がない場合は計算エラーを
返す。エラーなしで次回予定が空になるのは、単発を消化した場合に限る。

## 状態遷移

Agent ごとに操作を直列化し、予定更新と Run の登録を一括で行う。
待機・実行中に予定が来たら `skipped`（理由 `busy`）を記録する。
到着順に空き枠（既定10、変更可）を割り当てる。開始権を一度だけ取得し、
最新の指示を保存する。Session を開始または再開し、応答の
[スレッド ID](../symphony/CODEX_APP_SERVER.md) を使う。

| 操作 | 待機中（queued） | 実行中（running） |
| --- | --- | --- |
| Task・履歴の参照 | 可 | 可 |
| 編集 | 開始時に反映 | 次回から反映 |
| 無効化 | 待機を取り消す | 今回は継続 |
| 手動実行 | 409 `agent_busy` | 409 `agent_busy` |
| 取消 | キューから除く | 対象のターンを停止 |
| Session リセット | 開始前なら可 | 409 `agent_running` |
| 削除 | 待機も削除 | 409 `agent_running` |

未稼働・完了時は編集、リセット、削除が可能。リセットでは履歴と Session を残し、
スレッドを切り離す。リセットと削除では旧スレッドの廃棄要求を永続化する。
編集では会話を維持する。

待機中の取消には開始日時も指示の記録もない。実行後は最終回答付きの成功
`succeeded`、エラー付きの失敗 `failed`、取消 `cancelled`、時間切れ
`timed_out`、中断 `interrupted` のいずれかで終了する。
制限時間（既定30分、変更可）に達したらターンを停止する。取消と時間切れでは
Session を維持する。最初の終了結果だけを確定し、枠を一度だけ解放する。
遅れて届いた通知は無視し、自動再試行はしない。

## Codex プロセスの共有

サービスごとに 1 つの `internal/agent/codex.Client` を使う。`New` にはサービスが
管理する作業ディレクトリ `$TQ_HOME/system/agent-codex` の絶対パスを渡す。
プロジェクトの作業ツリーとは分離する。app-server に渡す環境変数は起動元の
`HOME` と `CODEX_HOME` だけとする。`CODEX_HOME` が相対パスなら作業ディレクトリの
変更前に解決し、未設定または空なら `$HOME/.codex` を使う。通常の Codex の
ログイン状態と信頼できるプロバイダー設定を共有する。認証情報は作業ディレクトリに
コピーしない。プロバイダーのエラー原文は Run 履歴やログに残さない。
サービスはインストール済みの Codex と標準入出力の識別情報を信頼する。
以下の制限はモデルの操作に適用する。Codex 自体はプロバイダーへの通信と
ローカルの状態保存を必要とする。

`RunRequest.Tools` に Project 専用の実行器を渡す。`Bind` の前にスレッド ID を
Agent と実行器の Project に結び付ける。実行中のターンと一致する
`item/tool/call` だけが、名前空間のない `tq` 関数を呼べる。同一ターン内の
呼び出し ID の重複、他のツール、承認要求は拒否し、実行器には引数だけを渡す。

`thread/start` の `thread.cliVersion` には SemVer 形式の完全なバージョン番号
（0.179.0 以上）を要求する。欠落、形式不正、下限未満の場合は `turn/start` の前に
Run を停止する。Run エラーで失敗した項目を確認し、検出したバージョンを Agent
実行環境の `codex --version` と照合する。応答全体や任意の識別子は表示しない。

`isolatedDynamicTools` は新規の一時スレッドに限り、
組み込みツール、継承した指示、MCP を除外する。隔離の有効化、バージョン、
環境が空であること、読み取り専用、ネットワーク無効、承認を求めない設定を
応答で確認してから指示を送る。ターンごとにも空の環境を指定する。
同じ Agent と Project が所有するスレッドだけを再利用し、所有者の不一致は拒否する。
再起動や切断で保存済み ID に対応するスレッドが失われた場合、次の Run で
新しい隔離スレッドを開始する。会話の文脈は引き継がず、実行履歴は残す。
保存済み ID が実行開始時の値と一致する場合だけ新しい ID に更新する。
保存に失敗した場合は指示を送信しない。隔離を確認できないため、
`thread/resume` は使用しない。
リセット後は空の ID を渡す。`Archive` は接続中の
一時スレッドの購読を解除する。

Codex CLI 0.179.0 以上と `tqdev` を PATH に置き、
`go test -race ./internal/agent/codex -run TestRealIsolation -count=1 -real-isolation`
を実行する。ローカルの模擬モデルと模擬トラッカーを使い、2 つの Project で
同じ app-server を同時に利用する。CI では最新版の Codex CLI を使い、公開ツール、
各 Project の結果、各ターンの 8 件の拒否、ファイル作成の有無、トラッカーへの
通信回数を確認する。

## 受付開始前の復旧

起動時点を復旧の基準とする。実行中は `interrupted` にし、待機中は順序を保って復元する。
Session の対応関係は維持する。停止中に基準時点までに到来した有効な予定は、
元の予定日時とともに `skipped`（理由 `downtime`）として記録し、再実行しない。
履歴の保存と同時に単発を消化し、定期は基準時点より後へ進める。
受付開始後に登録した即時実行は復旧処理の対象外とする。
