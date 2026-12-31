# Quint による形式検証

**段階 B。** 状態遷移、並行処理、複数操作にまたがる整合性を変更するときは、モデル検査を原則必須とします。PR にモデル、変更したルール、前提、検査した性質、結果を書きます。既存のモデルで扱えない場合はモデルを拡張するか、例外とする理由と代わりの検証結果を記載します。レビュアーは検査範囲が十分かを確認します。

実装のテストも維持します。モデル検査で確認できるのは、設定した範囲内でモデルの遷移が満たす性質です。仕様を起点とする開発への移行条件は [ADR 0010](../docs/adr/0010-quint.ja.md) にまとめています。

## 実行方法

ホストに[対応する Node.js](../docs/development.ja.md) と JDK 21 を用意し、リポジトリのルートから実行します。

```sh
make verify-specs
```

`specs/` 内にバージョンを固定した依存関係を導入し、満枠、再取得、残り枠の再計算のシナリオを実行してから、TLC で有限の状態グラフを検査します。初回は、モデルの変換と TLC の実行に使う Apalache を Quint がダウンロードします。ローカルのポート 8822 を空けておいてください。モデル検査だけを繰り返すには `npm --prefix specs run verify` を使います。

既存の Documentation ジョブでは、`specs/` 配下、`internal/orchestrator/coordinator/` 配下、`Makefile`、CI ワークフロー自体の変更時に実行します。比較元を取得できない場合も検査します。定期実行はありません。モデルを追加するときは[実行スクリプト](package.json)にシナリオと不変条件を登録し、[CI の対象パス](../.github/workflows/ci.yml)に対応する実装を追加します。

## Dispatcher

[モデル](orchestrator/dispatcher.qnt)の対象は、[Dispatcher](../internal/orchestrator/coordinator/dispatcher.go) が 1 つ、Run ID が 3 つ、同時実行上限が 2 の場合です。Dispatch は直列に呼び出し、準備中にも他のワーカーが終了できます。実行中のレコード数はポーリングごとに独立に 0〜2 件とします。プロセス内の実行権と重複して数える場合があり、残り枠が 0 以下になると次のポーリングまで新規取得を停止します。

| 操作 | 対応する実装 | 効果 |
|---|---|---|
| `poll` | `Dispatch` | 上限から実行中のレコード数と取得済みの実行権数を引いて残り枠を決める。 |
| `claim` | `Dispatch` と `claim` | 空きがあれば未取得の Run ID の実行権を確保する。 |
| `reject` | 準備中の `release` | 枠を消費せずに実行権を解放する。 |
| `launch` | `Dispatch` でのワーカー起動 | 実行権を保持して枠を 1 つ消費する。 |
| `finish` | `startRun` 終了時の `release` | 実行権を解放する。今回のポーリングでは枠を戻さない。 |

TLC は到達可能な全状態で次の 3 条件を検査します。

- `exclusive` は、同じ Run ID で準備中または実行中の処理が合計 1 件以下であることを確認します。
- `ownership` は、実行権を持つ Run の集合が、準備中と実行中の Run の集合と一致することを確認します。
- `capacity` は、準備中を含めたプロセス内の実行権数が固定の上限以下であることを確認します。

失敗時は TLC のログで状態の推移を確認します。例えば重複取得の防止条件を外すと、`claim(1) → launch → claim(1)` が可能になります。反例をシナリオで再現し、実装にも該当する場合は回帰テストを追加します。

[課題単位の排他](../docs/symphony/DEVIATIONS.ja.md)、複数プロセス間の調整、プロジェクト別の上限、復旧、活性は対象外です。Go の実装は[実行権の性質](../internal/orchestrator/coordinator/dispatcher_property_test.go)と[同時実行上限のテスト](../internal/orchestrator/coordinator/dispatcher_test.go)で別途検証します。モデルから生成した操作列を Go で再生する仕組みは今後導入します。
