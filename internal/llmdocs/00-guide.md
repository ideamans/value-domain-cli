# vd — バリュードメイン API CLI（AIエージェント向けリファレンス）

`vd` はバリュードメイン（Value Domain）の API（`https://api.value-domain.com/v1`）を
非対話で操作する CLI です。ドメイン・DNS設定・ネームサーバー・自動更新・有効期限・
移管・Whois・無料ネームサーバー・コアサーバー・VALUE-IP・APIログを扱います。
プロンプトは一切出ません。結果は stdout、注意書き（差分・認証元・request_id）は
stderr、エラーは stderr に `Error:` 付きで出て終了コードが非0になります。

このリファレンスはバイナリに埋め込まれています。`vd llm` は手元の版そのものを
説明するので、記憶より常にこちらを優先してください。

## 鉄則

1. **DNS は1件ずつ `vd dns add` / `vd dns remove` で変える。** API の DNS 設定は
   ゾーン全体を1つの文字列で持ち、PUT は全体の差し替えです。`vd api` で1行だけ
   PUT すると他のレコードがすべて消えます。add / remove は現在の設定を読んで
   書き戻し、差分（`+` / `-`）を stderr に出します。
2. **書き込みの前に `--dry-run`。** 送る内容と、どのアカウント（`認証: profile:…`）
   に送るかが出ます。料金が発生する操作（domains register・expiration extend・
   transfers create・servers create など）と取り消せない操作は `--yes` が無いと
   止まります。**`--yes` を付ける前に利用者の了承を文章で取ってください。**
3. **DNS 設定が効くのは委任先が Value Domain のときだけ。** ネームサーバーが他社
   （さくら・Cloudflare など）なら、`vd dns` の内容は使われていません。`vd dns get`
   はその場合 stderr に「注意:」を出します。委任先は `vd nameservers get <domain>`。
4. **機械処理は `--format json`。** text の表はセルを60文字で切ります。一覧の json
   には `paging.max`（**総件数**。ページ数ではない）と `count` が入ります。既定は
   1ページ分だけなので、全件が要るときは `--all`。
5. **`<domain>` はドメイン名でも domainid でもよい。** どちらも API がそのまま受けます。
6. **移管コード（authcode）とダイナミックDNSのパスワードは伏せて出ます。** 要るとき
   だけ `--reveal`。値を会話に貼らないでください（ドメインを持ち出せる値です）。

## 認証

API キー（Bearer トークン）1つで動きます。コントロールパネルの API 設定で発行します。

| 方法 | 内容 |
| --- | --- |
| 環境変数 | `VALUE_DOMAIN_API_KEY`（別名 `VALUEDOMAIN_API_KEY`・`VD_API_KEY`） |
| プロファイル | `pbpaste \| vd configure --name <名前> --key-stdin`。`~/.config/value-domain/` に保存（`XDG_CONFIG_HOME` を尊重、キーは `credentials.json` 0600） |
| フラグ | `--api-key`（シェル履歴に残るので非推奨） |

解決順: `--api-key` → 明示したプロファイル（`--profile` / `VD_PROFILE`）→ 環境変数 →
`default_profile`。**明示したプロファイルは環境変数より強い**（環境変数のキーで
別アカウントを触る事故を防ぐため）。何も明示しなければ環境変数が勝つので、CI は
環境変数だけで動きます。

確認は `vd auth status --verify`（キーを出さずに、出どころと管理ドメイン数を表示）。
何も設定が無いときも終了コード0で「未設定」と不足を表示します。`--verify` が
失敗したときだけ非0です。

## どのコマンドを使うか

| 知りたいこと・やりたいこと | コマンド |
| --- | --- |
| 持っているドメインの一覧・期限 | `vd domains list --all` |
| ドメインの詳細（状態・NS・連絡先） | `vd domains get <domain>` |
| 取得できるか | `vd domains search a.com b.jp` |
| DNS レコードを見る | `vd dns get <domain>`（本文だけ: `--records-only`） |
| DNS レコードを1件足す・消す | `vd dns add <domain> <type> <name> <value>` / `vd dns remove …` |
| ゾーンをまとめて書き換える | `vd dns get <d> --records-only > z.txt` → 編集 → `vd dns set <d> --records-file z.txt --dry-run` |
| 委任先（ネームサーバー）を見る・変える | `vd nameservers get` / `vd nameservers set --ns … --yes` |
| 自動更新を確認・変更 | `vd autorenew list --all` / `vd autorenew set <d> --domain on` |
| 期限切れが近いもの | `vd expiration list --all --format json`（`expirationdate` で絞る） |
| 更新（延長）する | `vd expiration extend <d> --years 1 --dry-run` → 了承後 `--yes` |
| 他社へ移管するための authcode | `vd transferlock get <d> --reveal`（先に `transferlock set --lock off`） |
| 他社で取ったドメインの DNS | `vd freedns …`（書式は `vd dns` と同じ） |
| 書き込みが本当に処理されたか | `vd logs list --order desc --limit 5` |
| 専用コマンドが無い API | `vd api [-X METHOD] /path [-q k=v] [-d '{json}']` |

## 典型的な流れ

### TXT レコードでドメイン所有を確認させる

```
vd nameservers get example.com                       # 委任先が value-domain.com か確認
vd dns add example.com txt @ '"google-site-verification=abc"' --dry-run
vd dns add example.com txt @ '"google-site-verification=abc"'
```

TXT の値は、渡した文字列が引用符ごとそのまま保存されます（実測）。既存の
レコードがダブルクォートで囲んでいれば、それに合わせてください（`vd dns get` で確認）。

### 期限が近いドメインを更新する

```
vd expiration list --all --format json | jq -r '.results[] | select(.expirationdate < "2027-01-31") | .domainname'
vd autorenew get example.com            # autorenew が 1 なら放っておいても自動更新される
vd expiration extend example.com --years 1 --dry-run
```

## 失敗したとき

| 症状 | 原因 | 対処 |
| --- | --- | --- |
| `HTTP 401: Authorization error.` | キーが無効・別アカウント | `vd auth status --verify`。キーを作り直す |
| `HTTP 400: domainname is invalid.` | そのアカウントに無いドメイン | `vd domains list --all` で名前を確かめる。`--profile` の付け忘れも疑う |
| `HTTP 500: Error 1 has occurred.` | 有効期限切れのドメイン（.jp など） | 再試行しても直らない。コントロールパネルで状態を見る |
| 書き込みで通信エラー | タイムアウト等 | **再実行しない**（課金が二重になりうる）。`vd logs list` で処理済みか確認 |
| `料金が発生します … --yes` | 安全装置 | 利用者の了承を取ってから `--yes` |
| DNS を変えたのに反映されない | 委任先が他社 | `vd nameservers get`。委任先側で変える |

## この CLI がしないこと

- ドメイン・サーバーの**解約や返金**（API に無い）。`vd domains delete` はアカウントの
  管理から外すだけで、ドメインは有効期限まで生きています
- SSL 証明書の申し込み（API ドキュメントが無いので未対応。`vd api` で叩く余地はある）
- 書き込みの自動再送（二重課金を避けるため。読み取りは 429・502・503・504 を再試行）
- API のレート制限は公開されていません。大量の連続呼び出しは避けてください

罠の詳細は次の章、各コマンドの全フラグは「コマンドカタログ」の章にあります。
