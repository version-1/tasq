---
id: codex-permissions
title: Codex の権限設定
---

# Codex の権限設定

課題を実行する前に、Codex が書き込める場所と実行できるコマンドを確認します。信頼できるリポジトリとフックを使い、認証情報や Git 履歴、リモートリポジトリ、システム設定への変更は承認の対象にします。

## Orchestrator が管理するワークツリー {#minimal-codex-permissions}

[登録したプロジェクト](project-management.md)では、Orchestrator が実行ごとにサンドボックスを設定します。例えば `demo` では、`tq config` で確認できるホームの下に次の領域を用意します。

| パス | 用途 |
| --- | --- |
| `projects/demo/repo.git` | 共有する Git オブジェクトと参照 |
| `projects/demo/worktrees/issue-<id>` | 対象の課題専用の作業ファイル |

書き込みは対象課題のワークツリー、必要な Git 管理領域、許可したキャッシュに限定します。他の課題のワークツリー、サービスのデータベース、元の作業ディレクトリには書き込み権限を追加しないでください。

## Codex を直接起動する場合

Tasq を介さずに Codex を起動する場合は、手元のサンドボックスと承認ポリシーを確認します。以下は `~/.codex/config.toml` で書き込み範囲を作業領域に限定し、必要に応じて承認を求める設定例です。

```toml
sandbox_mode = "workspace-write"
approval_policy = "on-request"
```

ワークツリーでは Git 管理領域が別の場所にある場合があります。権限を追加する前に `git rev-parse --git-common-dir` で確認し、ツールが必要とする管理領域やキャッシュだけを許可します。

## コマンドごとにルールを確認する

[Codex Rules](https://developers.openai.com/codex/rules) はコマンドの先頭部分で判定します。例えば Git の状態確認を許可する場合は、使用中の Rules ファイルに次のルールを追加します。ユーザー共通の設定は他のプロジェクトにも影響します。

```python
prefix_rule(
    pattern = ["git", "status"],
    decision = "allow",
    match = ["git status --short"],
)
```

編集したファイルを指定して判定を確認します。変更を読み込むには Codex を再起動します。

```sh
codex execpolicy check --pretty \
  --rules "${CODEX_HOME:-$HOME/.codex}/rules/default.rules" \
  -- git status --short
```

## 一連の操作に必要な権限を確認する {#verify-command-permission-coverage}

[Tasq Tools](tasq-tools.md) を導入し、使用中の Rules ファイルを `tasq-permission-check` で確認するよう Codex に依頼します。コマンドの判定だけを行うため、課題やコミット、PR は作成されません。手動で確認する場合は Codex CLI と `jq` を用意し、**Tasq 本体のリポジトリ**のルートで実行します。必要に応じて Rules のパスを変更してください。

```sh
bash .agents/skills/tasq-permission-check/scripts/check-execpolicy.sh \
  --rules "${CODEX_HOME:-$HOME/.codex}/rules/default.rules"
```

`PASS` は指定したファイルで許可されている操作です。`GAP` は許可の判定が得られなかった操作です。影響の大きい操作は承認を残し、必要なルールだけを追加して再確認してから、[自律実行](codex-autonomy-setup.md)に進みます。
