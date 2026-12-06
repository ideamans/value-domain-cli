# CLAUDE.md

`value-domain-cli`（バイナリ `vd`）はバリュードメインの API v1 を包む Go 製 CLI です。
アイデアマンズの `*-cli` シリーズの規約に従います（`ai-friendly-cli` スキル）。**公開リポジトリ**です。

## 構成

```
cmd/vd/main.go         エントリポイント。--llm のレガシー処理だけを持つ
cmd/*.go               コマンド定義（package cmd）。cmd.Root() が組み立て済みツリーを返す
  shared.go            list / get / write の組み立て部品。write.run が「認証元の表示 → --dry-run → --yes → 送信」の順を守る
  dns.go               DNS と無料ネームサーバー（ゾーンを読んで書き戻す）
internal/vdapi/        APIクライアント。cobra を知らない。再試行の方針はここ
internal/dnsrec/       records 文字列の解析・追加・削除・差分
internal/config/       認証情報の解決（--api-key > 明示プロファイル > 環境変数 > 既定プロファイル）
internal/output/       出力整形。stdout=結果 / stderr=注意書き の契約はここ
internal/llmdocs/      `vd llm` が出す埋め込みリファレンス
internal/gen-llmdocs/  90-commands.md の生成器
plugins/value-domain-cli/  配布する Claude プラグイン（vd-usage / vd-install）
```

## 機能を変えたら3点セットを更新する

コマンド・フラグ・既定値・出力形式を変えたら、次の3つを**同じコミットで**更新してください。

| | 対象 |
| --- | --- |
| ① ドキュメント | `README.md` |
| ② ヘルプ | cobra の `Short` / `Long` / `Example` |
| ③ **LLMナレッジ** | `internal/llmdocs/`（00・10・20）、`plugins/value-domain-cli/skills/*/SKILL.md`、`context7.json` の `rules` |

**①②が古ければ人間が読んで気づきますが、③が古いことには誰も気づきません。**
`90-commands.md` は生成物です。手で編集せず `go generate ./...`（または `/regen-ai`）で作り直します。

## 言語の使い分け

- `internal/llmdocs/` とコマンドのヘルプは **日本語**（日本のサービスで、API の説明もエラーも日本語のため）
- `plugins/*/skills/*/SKILL.md` と `context7.json` は **英語**（他のエージェントがこれで見つけるため）
- 配布する `SKILL.md` の frontmatter は `name` / `description` / `license` / `compatibility` / `allowed-tools` の5つだけ

## API について知っておくこと

- 仕様の正本は https://www.value-domain.com/api/doc/domain/（サーバーは `/api/doc/server/`）。
  ReDoc のページに OpenAPI 3.0 が `__redoc_state` として埋め込まれている（ダウンロード用の URL は無い）
- **ドキュメントと実際の応答は食い違う**（status が配列、ns が空文字で埋まる、一覧の ns が空 など）。
  実 API で確かめたことは `internal/llmdocs/10-pitfalls.md` にある。新しく踏んだらそこへ足す
- **お金が動く書き込みは再送しない**（`vdapi.Client.Do`）。HTTP 500 は期限切れドメインなどの恒久的な
  失敗に使われるので再試行しない。この方針を緩めないこと
- 料金が発生する・取り消せないコマンドは `write{Gate: true}`（`--yes` 必須）にする

## 実 API での確認

アイデアマンズのアカウントには本番のドメインが載っている。試すのは読み取りと `--dry-run` を基本にし、
書き込みを試すなら**委任先が Value Domain でない（DNS 設定が使われていない）ドメイン**で、追加したものは
同じ場で消して元に戻す。料金が発生するコマンドは実行しない。

## リリース

`cmd/root.go` の `PluginVersion` と `plugins/value-domain-cli/.claude-plugin/plugin.json` の `version` は
一致していなければならず、`cmd/plugin_test.go` が検査します。git タグとの一致は `release.yml` が検査します。
3つを同じコミットで上げてください。アーカイブ名は goreleaser の `project_name`（`value-domain`）です。
