# Tasq Docs Site

このディレクトリには、Tasq の Docusaurus ドキュメントサイトがあります。このサイトは、リポジトリ内の `docs/` にある開発者向け・利用者向けドキュメントを公開用に整理して提供します。

英語ドキュメントを一次情報として扱います。トピックを追加または変更する場合は、日本語ドキュメントも同期してください。

## コマンド

リポジトリルートから実行するコマンド:

```sh
make dev-docs
make dev-docs-ja
make dev-docs-build
make dev-docs-open
```

`docs/site/` の中で Docusaurus プロジェクトを直接扱う場合のコマンド:

```sh
npm install
npm start
npm run start:ja
npm run build
npm run serve
```

英語の開発サーバーは Docusaurus の既定ポートと、設定済みのベース URL を使います。

```text
http://localhost:3000/tasq/
```

ローカライズされたコンテンツをプレビューする場合は、日本語の開発サーバーを別に起動します。

```sh
npm run start:ja
```

```text
http://localhost:3000/tasq/ja/
```

Docusaurus の `start` は一度に 1 つの locale だけを配信します。すべての locale を含む本番ビルドをプレビューしたい場合は、`npm run build` のあとに `npm run serve` を使ってください。

プレビューサーバーは `sirv` を使い、`/tasq/0.4.x/` のようにドットを含むディレクトリの index.html を配信します。表示された URL をブラウザで開いてください。ポートは `npm run serve -- --port 4000` で変更できます。

## ディレクトリ構成

```text
docs/site/
  docs/                    Docusaurus の docs コンテンツ。
    getting-started/       概要、インストール、チュートリアル、セットアップ、コンセプト。
    guides/                利用者向けのタスクと運用ガイド。
    reference/             CLI、API、設定、スキーマのリファレンス。
  static/img/              静的な図表やその他のドキュメント画像。
  i18n/ja/                 Docusaurus の日本語ローカライズコンテンツ。
  src/
    css/custom.css         サイト全体のテーマ上書き。
  docusaurus.config.ts     サイト設定、ベース URL、locale、navbar、footer。
  sidebars.ts              docs sidebar の構成。
  package.json             npm scripts と Docusaurus 依存。
  package-lock.json        npm 依存グラフの lockfile。
  tsconfig.json            サイト用 TypeScript 設定。
```

次のディレクトリは生成物で、ソースファイルではありません。

- `node_modules/` は `npm install` で作成されます。
- `.docusaurus/` は Docusaurus の開発時と build 時に作成されます。
- `build/` は `npm run build` で作成されます。

## コンテンツ構成

公開される docs のソースは `docs/site/docs/` に置きます。docs-site は利用者向けドキュメントの正とします。リポジトリの `docs/design/` 配下にある内部設計ドキュメントは、開発者向けの設計記録として別管理し、より低レベルの実装詳細を含む場合があります。

現在のページ一覧とセクション構成は `sidebars.ts` を参照してください。sidebar は明示的に管理しています。`docs/site/docs/` に新しいページを追加し、そのページを navigation に表示したい場合は `sidebars.ts` も更新してください。

通常の図表には Mermaid を使います。より情報量の多い静的 overview が必要なページでは、手書き SVG を `static/img/` 配下に置きます。

## ローカライズ

Docusaurus は英語を default locale、日本語を追加 locale として設定しています。

このサイト外のリポジトリドキュメントでは、通常 `docs/development.md` と `docs/development.ja.md` のように英語版と日本語版を同期したペアとして管理します。docs-site の README や元になるドキュメントで新しいトピックを追加する場合も、同じルールを適用してください。

Docusaurus page では、英語 source を `docs/site/docs/` に置き、日本語 localized page を `docs/site/i18n/ja/docusaurus-plugin-content-docs/current/` に置きます。

## ドキュメントのバージョン管理

文書間のリンクには `[インストール](install.md)` のような相対 Markdown リンクを使います。Docusaurus が同じ言語・版の文書を参照できます。`npm run build` は HTML 生成後に文書間のリンクを検査し、言語や版の変化とフラグメントの欠落を検出します。

v0.5.x の更新先は `docs/`、`sidebars.ts`、`i18n/ja/docusaurus-plugin-content-docs/current/` と `current.json` です。
`current` は `/tasq/` と `/tasq/ja/` で公開します。固定した v0.4.x はそれぞれの直後に `0.4.x/` が入ります。
ヘッダーで同じページのまま版と言語を切り替えられるよう、文書 ID を揃えます。ブログ記事は全版で共通です。

v0.6.x の開始前に v0.5.x を固定する場合は、`docs/site/` で次の手順を実行します。

1. リリース対象コミットに未コミットの変更がない状態で、`npx docusaurus docs:version 0.5.x` を一度だけ実行します。
2. `versions.json`、`versioned_docs/`、`versioned_sidebars/`、日本語の `version-0.5.x/` と `version-0.5.x.json` を確認します。既存の旧版は変更しません。
3. `docusaurus.config.ts` に `'0.5.x': {label: 'v0.5.x', path: '0.5.x'}` を追加します。`lastVersion: 'current'` とルートパスを維持し、current のラベルを `v0.6.x` に変更します。日本語の両版の `version.label` も各ラベルに揃えます。
4. `npm run build` と `npm run serve` を実行します。英日で直接アクセス、ヘッダーの切替、サイドバーとフッターのリンクを確認し、スナップショットと設定をまとめてコミットします。

## ブログ記事

英語の原文を `blog/2026-01-01-example.md` に、日本語訳を
`i18n/ja/docusaurus-plugin-content-blog/2026-01-01-example.md` に置きます。
言語を切り替えても同じ記事を開けるように、ファイル名と `slug` は英日で揃えます。
タイトルと本文は翻訳します。

```md
---
title: 記事の例
slug: example
---

記事の概要です。

<!-- truncate -->

記事の本文です。
```

`docs/site/` で `npm run build` を実行し、続けて `npm run serve` を実行します。
ローカルサーバーで英語の **Blog**（`/tasq/blog`）と日本語の **ブログ**（`/tasq/ja/blog`）を開きます。
各一覧でタイトルを選び、記事ページで言語を切り替えてください。
記事がない場合も両言語の一覧を開けます。

## 編集ガイドライン

- サイト設定は `docusaurus.config.ts` に置きます。
- navigation 構成は `sidebars.ts` に置きます。
- 見た目の調整は `src/css/custom.css` または page-local な CSS module に置きます。
- `.docusaurus/`、`build/`、`node_modules/` 配下の生成物は編集しません。
- サイトのコンテンツ、設定、スタイルに影響する変更は、公開前に `make dev-docs-build` を実行してください。
