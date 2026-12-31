---
id: codex-setup
title: Codex のセットアップ
---

# Codex のセットアップ

Orchestrator は課題の実装に、Agent Service は定期タスクの実行に Codex を使います。サービスを起動するユーザーで認証します。

## CLI をインストールする

[Codex CLI の公式手順](https://developers.openai.com/codex/cli/)に沿ってインストールし、サービスを起動する環境の `PATH` から `codex` を実行できるようにします。定期タスクには **Codex CLI 0.179.0 以上**が必要です。

```sh
command -v codex
codex --version
```

## ログイン状態を確認する {#codex-authentication}

サービスと同じ `CODEX_HOME`（既定は `$HOME/.codex`）で `codex login status` を実行します。未認証なら次の手順でログインします。

```sh
codex login
codex login status
```

サービスはこのログイン状態を使うため、認証情報のコピーは不要です。`PATH` や `CODEX_HOME` を変えたら、実行中の処理が終わってから `tq service stop` と `tq service start` で再起動してください。ログイン方法は [Codex の認証](https://developers.openai.com/codex/auth)を参照してください。

GitHub の認証は別に必要です。PR 作成前に `gh auth status` を確認します。[Codex の権限設定](codex-permissions.md)を確認したら、[エージェントチュートリアル](../getting-started/agent-tutorial.md)や [Agent タスクの設定](agent-tasks.md)に進みます。
