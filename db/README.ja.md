# Database Management

Tasq は SQLite schema change を versioned migration files で管理します。

Service startup は schema object を自動作成・自動変更しません。Issue-tracker と orchestrator の store は pending migration の有無だけを確認します。Pending migration がある場合、service startup は `tq migrate` の実行を促して失敗します。

## Layout

- `db/migrations/issue-tracker/`: issue-tracker database 用の ordered migrations。
- `db/migrations/orchestrator/`: orchestrator database 用の ordered migrations。
- `db/schema/issue_tracker.sql`: 全 migration 適用後の issue-tracker schema reference snapshot。
- `db/schema/orchestrator.sql`: 全 migration 適用後の orchestrator schema reference snapshot。

`db/schema/*.sql` files は documentation と review aid です。Runtime code は startup schema change のためにこれらを embed または実行してはいけません。

## Migration Files

各 migration は SQL file の pair です。

```text
<version>_<name>.up.sql
<version>_<name>.down.sql
```

Version は timestamp-like string で、lexical order で適用されます。すべての `.up.sql` file には対応する `.down.sql` file が必要です。

## Commands

### Agent

`tq migrate agent` で `db/migrations/agent/` の移行を
`$TQ_HOME/system/data/agent.sqlite` に適用します。`tq migrate agent status` で
適用状況を確認し、`tq migrate agent down` で直近の移行を取り消せます。
初回の移行を取り消すと Agent の全データが消えます。いずれの操作も他の 2 つの
DB には影響しません。スキーマは `db/schema/agent.sql` を参照してください。

他サービスから保持するのは Project の数値 ID だけです。Task、Agent、Session は
主キーを共有し、遅延外部キー制約によりコミット時に 3 件が揃っていることを保証します。
接続ごとに外部キーを有効にしてください。Session の初期スレッド ID は NULL です。
Task を削除すると Agent、Session、Run も削除され、同じトランザクションで
紐づいていたスレッド ID を破棄待ちとして記録します。部分一意インデックスにより、
待機中または実行中の Run は Task ごとに 1 件までです。実行開始時に指示を保存するため、
その後の編集は過去の結果に影響しません。

### Issue tracker

issue-tracker の未適用の移行を適用します。

```sh
tq migrate
```

issue-tracker の直近の移行を 1 つ取り消します。

```sh
tq migrate down
```

Applied / pending migration を確認します。

```sh
tq migrate status
```

Dev container workflow では次を使います。

```sh
make run-migrate
```

`make dev-up` は service startup 前に `run-all` 経由で migration を実行します。

## Changing Schema

Database schema を変更するとき:

1. 対象 database directory に新しい migration pair を追加する。
2. 対応する `db/schema/*.sql` reference snapshot を更新する。
3. Migration behavior と影響を受ける store behavior の test を追加または更新する。
4. `go test ./...` を実行する。

Store startup に inline schema migration code を追加してはいけません。Schema changes は migration files で表現し、適用状態を `schema_migrations` で確認できるようにします。

