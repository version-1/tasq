---
id: software-factory
title: Software Factory
---

# Software Factory

検索機能を開発するとき、チームは「検索 API をどう実装するか」と「実装の結果を見て、次に何に取り組むか」を判断します。

Tasq では、この2つの判断を繰り返しながら開発を進める仕組みを **Software Factory** と呼びます。**Inner Loop** で課題に沿って実装し、**Outer Loop** でその結果をもとに、新しい課題を作るか、既存の計画を見直すか、今は何もしないかを判断します。

## 2つのループをつなぐ仕組み {#loops}

```mermaid
flowchart TB
  A["Outer Loop<br/>Agent Service"] -->|課題を作成・更新| T["Issue Tracker"]
  T -->|状態・コメント| A
  T -->|実行可能な課題| B["Inner Loop<br/>Orchestrator<br/>コーディングエージェント"]
  B -->|作業結果・PR へのリンク| T
```

2つのループをつなぐのが [Issue Tracker](issue-tracker.md) です。課題には計画、依存関係、進捗、作業結果を記録します。図の矢印は情報の流れを示しています。[Orchestrator](orchestrator.md) は定期的にキューを取得し、[Agent Service](agent-service.md) はタスクの実行時にプロジェクトの状況を確認します。

## 検索 API の実装から次の課題が生まれるまで {#example}

1. **計画を立てる。** 検索機能の要件をまとめた Epic をもとに、API、画面、結合テストの3つの課題に分けるよう Agent Service に依頼します。結合テストの依存先には、API と画面の両方を指定します。
2. **独立した課題を並行して進める。** 実装する2件を `ready` にします。自動実行が有効で実行枠に空きがあれば、Orchestrator は別々の Git ワークツリーで両方の作業を進められます。結合テストは `ready` でも、API がレビュー中なら待機します。
3. **結果を記録する。** 両方の実装が完了すると、結合テストが実行対象になります。たとえば、検索語が空だとエラーになることがわかったら、コーディングエージェントに再現手順をコメントに残してもらいます。
4. **次の作業を判断する。** Agent Service は次の定期実行でコメントを読み、同じ問題の課題がなければ修正案を `backlog` に登録できます。すでに対応中なら、その課題に再現手順を追記できます。

## 人が判断すること {#control}

開発の目標、レビューが必要な変更、作業を開始する条件は人が決めます。初めてのタスクでは、まず Agent Service に調査結果の報告だけを依頼します。次に、起票先を `backlog` に指定して、人が内容を確認します。手順が明確な作業なら、完了条件を示して `ready` での起票を任せることもできます。

作業の開始と PR の承認は別々に管理できます。[Auto Merge](../../guides/web-ui-operations.md#auto-merge) を使う場合も、リポジトリが求めるチェックと承認が必要です。

計画づくり、進捗の確認、継続的な保守の例は [Agent Service](agent-service.md) で紹介します。
