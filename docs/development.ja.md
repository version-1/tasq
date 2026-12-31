# Development Workflow

## Local Development Quick Start

Local development では `make` 経由で Docker Compose を使います。

```sh
make dev-up
```

開発コンテナは Go 1.26.10 と Node.js 22.23.4 を提供します。コンテナ外で
リポジトリの Go または Node.js コマンドを実行する場合は、Go 1.26.10–1.26.x または 1.27.3 以降、
および Node.js 22.23.4–22.x、24.22.1–24.x、26.12.1–26.x のいずれかを使用してください。

開発コンテナを更新した後は、コンテナを再ビルドしてください。既存の Go バイナリも
再ビルドして再デプロイする必要があります。toolchain を更新しても、すでにビルド済みの
バイナリには反映されません。

このコマンドは `dev` container と OpenAPI UI を起動し、`dev` container 内で issue-tracker、orchestrator、agent、Web UI を起動します。Docker Compose が host ports を自動割り当てし、割り当てられた URLs を表示します。

URLs を再表示します。

```sh
make dev-ports
```

環境を停止します。

```sh
make dev-down
```

利用可能な development commands を一覧します。

```sh
make help
```

### Linux/WSL2 Sandbox Prerequisite

Codex は Linux sandboxing に Bubblewrap を使います。Dev image は `bubblewrap` を install しますが、Codex の sandboxed command を安定して動かすには Linux / WSL2 host 側でも unprivileged user namespace creation が許可されている必要があります。Codex が `bwrap: No permissions to create a new namespace` を報告する場合は、image に package がないだけではなく、host または Docker runtime の capability issue として扱います。

## Worktree 運用

作業はリポジトリ直下の `.worktrees/1` から `.worktrees/n` までの連番ディレクトリに worktree を作成し、そこを作業ディレクトリとして使います。

同時に複数の作業を行う場合は、作業単位ごとに未使用の番号を割り当て、既存の worktree と混在させないでください。

例:

```sh
git worktree add .worktrees/1 <branch>
git worktree add .worktrees/2 <branch>
```

作業開始前に `.worktrees/` 配下の既存番号を確認し、次に空いている番号を使います。

## Task Flow

タスクの開始から引き継ぎまでは、この流れを使います。

1. タスクの範囲、期待される成果物、影響しそうなファイルまたはコンポーネントを確認します。
2. 新しい task branch を作成する作業では、`cmd-start-branch` で作業を開始します。
3. 編集前に current branch と working tree を確認します。

   ```sh
   git status --short --branch
   ```

4. code または documentation を変更する前に、関連する設計ドキュメントと workflow document を読みます。

   - [docs/design.md](design.md)
   - 変更対象 area の component-level workflow document

5. 既存のコンポーネント境界と所有関係に合わせて、焦点を絞った変更を行います。
6. contract、setup、developer workflow に影響する場合は、関連 documentation と generated artifacts も更新します。
7. まず最小限で有用な検証を実行し、shared behavior、contract、persistence、user-facing flow に影響する変更では検証範囲を広げます。
8. Pull Request を作成する前に final diff を確認します。

   ```sh
   git diff
   git status --short
   ```

9. `cmd-create-pr` を使って、タスクの Pull Request を作成または更新します。
10. Pull Request URL、変更したファイル、実行した検証、残っているリスクまたはスキップした確認を簡潔にまとめて引き継ぎます。

## GitHub 操作

Pull Request の確認、作成、状態確認などの GitHub 操作には GitHub CLI (`gh`) を使います。

## Verification

標準の Compose-backed checks を実行します。

```sh
make dev-test
```

Go services と Web UI の両方に影響する変更を handoff する前は、broader build check を実行します。

```sh
make dev-build
```

## API 生成

Frontend API client の生成には `generate:api` を使います。

Generated Web UI API clients は、次の service を対象にします。

- Issue Tracker: `docs/openapi/issue-tracker.yml` から `cmd/web/frontend/apps/issue-tracker/src/lib/generated/issue-tracker.ts` を生成します。
- Orchestrator: `docs/openapi/orchestrator.yml` から `cmd/web/frontend/apps/issue-tracker/src/lib/generated/orchestrator.ts` を生成します。
- Agent: `docs/openapi/agent.yml` から `cmd/web/frontend/apps/agent/src/lib/generated/agent.ts` を生成します。

API contract を変更するときは、同じ変更内で次の artifacts を更新します。

1. `docs/openapi` 配下の owning service OpenAPI document。
2. `cmd/web/frontend` で Agent は `npm run generate:api -w @tasq/agent`、Issue Tracker と Orchestrator は `npm run generate:api` でクライアントを再生成します。

変更した endpoint が standalone frontend development で使われる場合は、`cmd/web/frontend/apps/issue-tracker/src/mocks` 配下の MSW handlers と fixtures も更新します。

## Documentation Updates

Documentation を更新するときは、英語版の `.md` と日本語版の `*.ja.md` を同期させます。

- 同じ content change に対して両方のファイルを更新します。
- 片方の language file しかない場合は、対応するもう片方を追加します。
- 英語版と日本語版の links を揃えます。
- 日本語版の `*.ja.md` は `AGENTS.md` から link しなくてかまいません。`AGENTS.md` では英語版の `.md` を link します。
- `AGENTS.md`、`WORKFLOW.md`、`cmd/web/frontend/AGENTS.md` のようなエージェント指示ファイルは、この英日ペア規約の対象外とします。単一言語の運用ファイルとして扱います。
- ADR は historical decision record として扱います。typo や broken link のような明らかな mechanical fix を除き、後続 decision に合わせて過去 ADR を書き換えません。新しい decision が過去 ADR を変更または制約する場合は、新しい ADR 側にその変更と関係を書きます。

## Repository Documentation

このセクションは、repository documentation の唯一の索引です。この一覧を他の場所に複製せず、このセクションへリンクしてください。

- [ロードマップ](../ROADMAP.ja.md): 課題管理を中心とする製品の方向性、移行段階、orchestrator のサポート方針。
- [TQ Factory plugin](../plugins/tq-factory/README.ja.md): tq の課題とコメントを正本として外部エージェントと連携する workflow package。
- [WORKFLOW.md](../WORKFLOW.md): orchestrator が使う Symphony runtime workflow contract。
- [docs/design.md](design.md): system architecture と service boundaries。
- [テスト方針](testing.ja.md)では、プロパティベーステストの適用基準、ローカルでの実行方法、失敗の再現手順を説明します。
- [形式検証](../specs/README.ja.md)では、Quint モデルの対象範囲と TLC の実行手順を説明します。
- [Managed Project](design/managed-project.ja.md) でリポジトリ管理の責務、権限、段階移行を説明します。
- [docs/design/deployment.ja.md](design/deployment.ja.md): release tag 作成、GitHub Actions、GoReleaser の deployment flow。
- [docs/references/makefile.ja.md](references/makefile.ja.md): Makefile targets、variables、local development command reference。
- [cmd/issue-tracker/WORKFLOW.md](../cmd/issue-tracker/WORKFLOW.md): issue-tracker development workflow。
- [cmd/orchestrator/WORKFLOW.md](../cmd/orchestrator/WORKFLOW.md): orchestrator development workflow。
- [cmd/web/WORKFLOW.md](../cmd/web/WORKFLOW.md): Web UI development workflow。
- [docs/design/web.md](design/web.md): Web UI structure と styling conventions。
- [docs/openapi/issue-tracker.yml](openapi/issue-tracker.yml): issue-tracker OpenAPI contract。
- [docs/symphony/README.md](symphony/README.md): Symphony documentation index。
- [docs/symphony/SPEC.md](symphony/SPEC.md): Symphony orchestration and runner specification。
- [docs/symphony/DEVIATIONS.md](symphony/DEVIATIONS.md): Symphony specification からの intentional deviations。

## Operational Notes

- Runtime state と SQLite files は repository の `.tasq/` 配下に作成され、git からは無視されます。
- Compose は Go module/build caches、`cmd/web/frontend/node_modules`、Codex login state、GitHub CLI login state を named Docker volumes に保存します。
- 管理対象プロジェクトでは保存済みの設定と `AGENTS.md` を使います。`WORKFLOW.md` を読み込むのは旧形式のプロジェクトだけです。
- Compose の Agent はコンテナ内の `127.0.0.1:8082` で待ち受けます。専用UIの確認には下記の4サービスを使います。
- Codex を device auth で認証し、authentication を `codex-home` Docker volume に永続化するため、初回に `make dev-codex-login` を実行します。
- GitHub CLI を認証し、Git が `gh` を HTTPS credential helper として使うよう設定し、credential を `gh-config` Docker volume に永続化するため、初回に `make dev-gh-login` を実行します。Dev container から push する場合は HTTPS Git remote を使います。
- Codex または GitHub access が必要な agent workflow を実行する前に、`make dev-codex-status` と `make dev-gh-status` で dev container が認証済みであることを確認します。

## Agent の結合試験

Python 3.10 以上、Git、Node.js、双方向の切り替えに対応した `tqdev` を PATH に通します。
リポジトリのルートで実行します。第2引数には移行前の4サービスのディレクトリを指定します。旧版も Web の `-agent-url` と Agent の `-web-url` に対応している必要があります（例：`3e75761`）。省略すると新版でデータを作ります。

```sh
(cd cmd/web/frontend && npm ci && npm run build:apps)
mkdir -p .tmp/bin
go build -o .tmp/bin/ ./cmd/web ./cmd/agent ./cmd/issue-tracker ./cmd/orchestrator
python3 scripts/agent-smoke.py .tmp/bin ~/.tasq-dev/system/bin
```

試験は `.tmp` 内の隔離ホームで Git と Codex のスタブを使い、代替ポートで4サービスを起動します。
同じDBで再起動し、タスクと履歴のID、相互リンク、CLIとの更新、Agent停止中の課題操作、実行の復旧を確認します。
専用UIを jsdom で操作し、複数作成、コピー、1件だけ拒否した後の再試行を確認します。

## tq CLI

利用者向けの [CLI リファレンス](site/i18n/ja/docusaurus-plugin-content-docs/current/reference/cli-reference.md)を `tq` の正典とします。Compose 固有の 1 つの実行方法と必要条件は、[Compose 開発環境での `tq`](references/tq.ja.md)を参照してください。
