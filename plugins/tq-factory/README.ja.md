# TQ Factory plugin

English counterpart: [README.md](README.md).

TQ Factory は、Tasq の `tq` CLI で作業を管理するプロジェクト向けに、コーディングエージェントの進め方を提供するプラグインです。外部エージェントまたは人間が実作業を担い、課題とコメントを使って範囲を限定した作業を管理します。Tasq の従来の orchestrator は起動せず、エージェントを常駐実行したり、内蔵モデルでドキュメントを生成したりもしません。

## Codex に TQ Factory を導入する

Git と Codex CLI（0.179.0 で検証）を用意し、シェルで次の 1 行を実行します。公開リポジトリから取得し、マーケットプレイスへの登録とプラグインのインストール・有効化を行います。

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tq-factory@tasq
```

必要な承認はクライアントで行ってください。導入後は CLI で新しいセッションを開始します。デスクトップアプリを使う場合は再起動してください。

起動中の課題トラッカーと登録済みのプロジェクトに `tq` で接続できることを確認し、「tq-factory で my-project の未完了課題を読み取り専用で整理して」と依頼します。`my-project` は自分のプロジェクトキーに置き換えてください。

従来の orchestrator は起動せず、実行権限やマージ権限も付与しません。組織のポリシーは引き続き適用されます。

### 更新と復旧

新版を取得するには次の 1 行を実行し、導入時と同様に新しいセッションを開始します。

```sh
codex plugin marketplace upgrade tasq && codex plugin add tq-factory@tasq
```

失敗時は非ゼロで終了します。コマンドが見つからない場合は Git と Codex CLI をインストールまたは更新し、取得に失敗した場合は GitHub への接続を確認してください。`codex plugin marketplace list` で同名の別の配布元が見つかった場合は削除せず、管理者に確認してください。途中で止まった場合は原因を解消し、同じ行を再実行します。`codex plugin list --json` で `tq-factory@tasq` の `installed` と `enabled` がともに `true` か確認できます。

### Claude Code での導入

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tq-factory@tasq
```

更新には次の行を使います。導入・更新後は Claude Code を再起動してください。

```sh
claude plugin marketplace update tasq && claude plugin update tq-factory@tasq
```

### 検証範囲

Codex CLI 0.179.0 と Claude Code 2.1.311 は共通の `.claude-plugin/marketplace.json` を読み込めます。両方で設定を隔離し、公開 URL をローカルのテスト用 Git リポジトリに向けて、初回導入、有効化、0.1.0 からテスト版 0.1.1 への更新を確認しました。Codex では再実行後も登録は 1 件で、他のプラグイン設定も維持されました。新しいセッションで `tq-factory:tq-factory` が有効と表示されました。承認の表示はありませんでした。デスクトップアプリは未検証です。

### 利用条件

対象プロジェクトには次が必要です。

- `tq` から到達できる issue-tracker が起動していること。
- 登録済みのプロジェクトキーがあること（`tq project list`）。
- 対象の課題とコメントを読み書きする権限があること。

ローカルの既定値以外の tracker を使う場合は、`TQ_API_URL` を設定するか `--api-url` を指定します。書き込む前に `tq --output json issue list --project <project-key>` を実行し、接続先を確認します。

## 最小の流れ

1. プロジェクトキーと具体的な目標を渡し、エージェントに `tq-factory` を使うよう依頼します。
2. エージェントは Tasq に目標課題と子課題を作成または再開します。
3. 外部エージェントは、割り当てられた子課題を分離したワークスペースで進め、`tq comment add` で進捗と引き継ぎの根拠を記録します。
4. 実装担当とは独立した reviewer が検証結果を残します。権限を持つ担当者が、検証済みの課題を完了にし、目標の一覧を更新します。

正確なコマンド形式と状態の扱いは、[skill](skills/tq-factory/SKILL.md)と、そこから参照するワークフローの説明を確認してください。

## オフライン検証シナリオ

`tq` を呼び出さずに、[scenario](skills/tq-factory/evals/offline-scenario.md)を確認できます。架空のエージェント実行環境を前提にせず、安全な課題の状態と引き継ぎを判断できるかを検証します。
