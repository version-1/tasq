# テスト方針

プロパティベーステスト（PBT）では、さまざまな入力を生成し、共通して成立する性質を検証します。境界値と既知の不具合には具体例を使い、コンポーネント間の契約は結合テスト、利用者の操作は E2E テストで確認します。

## 挙動を変更するとき

状態遷移、並行処理、複数操作にまたがる整合性を変更する場合は、[Quint によるモデル検査](../specs/README.ja.md)も原則必須です。モデルの検査と実装のテストをそれぞれ行います。例外とする場合は、理由と代わりの検証方法を PR に書きます。

- Go と TypeScript のドメインルール、正規化、変換、解析、グラフ、スケジューリング、状態遷移では **原則必須** です。
- 永続化、トランザクション、フロントエンドの状態管理では **推奨** します。HTTP ハンドラーに関わる不変条件は、その責務を持つ層で検証します。表示だけの変更と自動生成ファイルは対象外です。
- PR に検証する性質と、対応する新規または既存のテストを記載します。例外とする場合は、PBT の効果が小さい理由と代わりの検証方法を書きます。レビュアーはその妥当性を確認します。[ADR 0009](adr/0009-property-based-testing.ja.md) に判断の背景をまとめています。

## テストの書き方

1. 実装から独立した性質を定義します。例えば、循環を生む更新を拒否した後も、保存済みの依存関係は変わらないはずです。状態遷移では操作ごとに簡単な参照モデルと比較します。
2. 入力の範囲を絞り、不正な値も含めて直接生成します。時刻や外部サービスを制御し、反例を縮小しても再現できるように試行ごとに状態を初期化します。生成処理は複数箇所で使う段階で共通化します。
3. テストは実装の近くに置きます。Go は `*_property_test.go` に `TestProperty…` を定義し、`rapid.Check` を使います。Vitest は `*.property.test.ts` で[共通テストモジュール](../cmd/web/frontend/test/property.ts)から `fc` を読み込みます。[Go の実行権管理](../internal/orchestrator/coordinator/dispatcher_property_test.go)と [Web の依存グラフ](../cmd/web/frontend/apps/issue-tracker/src/features/dashboard/components/dependencies/graph.property.test.ts)が実装例です。

## 実行と失敗の再現

既存の Go と Web の CI ジョブで、通常のテストとして性質ごとに 100 回試します。定期実行はありません。通常の検証には `make dev-test` を使います。ホストで試行回数を増やす場合は[対応する開発環境](development.ja.md)を用意し、リポジトリのルートから実行します。

```sh
(cd cmd/web/frontend && npm ci && npm run build:apps)
make test-properties               # 性質ごとに 1 万回
make test-properties PBT_RUNS=500
```

以下の例のテスト名と seed を失敗ログの値に置き換えます。fast-check では path も転記し、`-t` で対象を 1 件に絞ります。再現時はコードと依存関係のバージョンを揃えます。

```sh
go test ./internal/issue/domain/entity -count=1 -run '^TestPropertyIssueTitle$' -rapid.seed=123
cd cmd/web/frontend
PBT_SEED=123 PBT_PATH=0 npm test -w @tasq/agent -- schedule.property.test.ts -t 'round-trips recurring'
```

縮小した反例を回帰テストとして残します。元の性質を検証するテストも維持し、修正後に新しい入力で再実行します。
