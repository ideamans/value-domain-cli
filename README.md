# value-domain-cli（`vd`）

[バリュードメイン（Value Domain）](https://www.value-domain.com/) の
[API](https://www.value-domain.com/api/doc/domain/) をコマンドラインから操作する CLI です。
プロンプトを出さないので、スクリプトや AI エージェントからそのまま使えます。

- ドメインの一覧・詳細・空き検索・新規登録・更新（有効期限の延長）
- **DNS レコードを1件ずつ追加・削除**（API はゾーン全体の差し替えしか持たないので、読んで書き戻す。差分を表示）
- ネームサーバー・自動更新・移管ロックと移管コード・Whois・DNSSEC・プライベートネームサーバー・所有者の変更
- 他社からの移管申請、無料ネームサーバー、コアサーバー、VALUE-IP、API ログ
- 専用コマンドの無いエンドポイントは `vd api` で直接

## インストール

[Releases](https://github.com/ideamans/value-domain-cli/releases) から自分の環境のアーカイブ
（`value-domain_<版>_<os>_<arch>.tar.gz`）を取り、中の `vd` を PATH に置きます。

```bash
go install github.com/ideamans/value-domain-cli/cmd/vd@latest   # Go がある場合
```

## 認証

コントロールパネルの API 設定で API キー（Bearer トークン）を発行し、どちらかで渡します。

```bash
export VALUE_DOMAIN_API_KEY=...            # 環境変数（CI やエージェント向け）
pbpaste | vd configure --key-stdin         # ~/.config/value-domain/ に保存（シェル履歴に残らない）
vd auth status --verify                    # どのキーが使われ、通るかを確認
```

複数のアカウントは名前付きプロファイルで使い分けます（`vd configure --name client-a --key-stdin`、
`vd --profile client-a …`）。明示したプロファイルは環境変数より優先されます。

## 使い方

```bash
vd domains list --all                                  # ドメインと有効期限
vd dns get example.com                                 # DNS レコード
vd dns add example.com txt @ '"site-verification=abc"' --dry-run
vd dns add example.com txt @ '"site-verification=abc"'
vd dns remove example.com a old
vd nameservers get example.com                         # 委任先
vd autorenew get example.com
vd expiration extend example.com --years 1 --dry-run   # 料金が発生する操作は --yes が無いと実行しない
vd domains search my-new-name.com
vd api /domains/example.com/whois                      # 生の API
```

- 機械処理は `--format json`（既定は人間向けの表）
- 書き込みはすべて `--dry-run` で送信内容を確認できます。料金が発生する操作と取り消せない操作は `--yes` が必要です
- 移管コードとダイナミック DNS のパスワードは `--reveal` を付けたときだけ表示します
- 書き込みは通信エラーでも再送しません（更新の二重課金を避けるため）。`vd logs list` で処理済みか確認できます

全コマンドとフラグは `vd --help`、`vd <command> --help`、または `vd llm`。

## AI エージェントから使う

`vd llm` が、手元のバイナリに埋め込まれたエージェント向けリファレンス（鉄則・認証・
どのコマンドを使うか・API の罠・全コマンドのカタログ）を出力します。

Claude Code ではプラグインとして入れられます。

```
/plugin marketplace add ideamans/claude-public-plugins
/plugin install value-domain-cli@ideamans-plugins
```

`vd-usage`（使い方）と `vd-install`（インストール）の2つのスキルが入ります。
Copilot / Cursor / Gemini CLI には `gh skill install ideamans/value-domain-cli/plugins/value-domain-cli/skills/vd-usage` で入ります。

## ライセンス

MIT
