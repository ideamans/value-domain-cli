# API の罠（実測）

公式ドキュメント（https://www.value-domain.com/api/doc/domain/ 、OpenAPI 3.0）と
実際の応答が食い違うところと、知らないと事故になるところです。2026-12 に実APIで
確かめました。

## 応答の形

- **エラーは `{"errors": {...}}`（オブジェクト）**。`/domainsearch` のような複数対象の
  エンドポイントだけ `{"errors": [{...}, ...]}`（配列）。どちらにも `code`・`message`・
  `request_id` が入り、`vd` は両方を1行のエラーにまとめます。
- **`paging.max` は総件数**です（ページ数ではない）。`limit` を省くと API の既定件数
  しか返りません。`vd … list --all` は `max` に達するまでページをたどります。
- `GET /domains/{domain}` の `status` は**配列**（例 `["ACTIVE"]`）、`whoisproxy` は**数値**。
  ドキュメントはどちらも文字列と書いています。
- **ネームサーバーの配列は5枠に空文字で埋められて返ります**（`["ns1…","ns2…","","",""]`）。
  `vd` は空文字を取り除いて出します。
- **`GET /domains/nameserver`（一覧）の `ns` は当てにならない。** 一覧では全部空なのに
  `GET /domains/{domain}/nameserver` では値が返るドメインがありました。委任先を
  判断するときは必ず `vd nameservers get <domain>`（1件取得）を使ってください。
- プライベートネームサーバーが1件も無いとき、API は `hostname` が空の行を1件返します。
  `vd privatens list` はそれを除いて「0件」にします。
- 連絡先（`contact`）のキーはドメインのレジストリによって違います。GMO 経由の gTLD は
  `registrant.firstname` のような入れ子、JPRS の .jp は `RegistrantName` のような平らな形で
  返りました。書き込み（`whois set`）は入れ子の形だけがドキュメントにあります。

## DNS 設定

- **ゾーン全体が1つの文字列（`records`）で、PUT は全体の差し替え。** 1行ずつの
  エンドポイントはありません。`vd dns add / remove` は読んでから書き戻します。
  同時に別の人がコントロールパネルで変えると、後から書いたほうが勝ちます。
- 行の書式は `<タイプ> <名前> <値>`（小文字のタイプ、名前の `@` はドメイン自身）。
  MX は `mx <メールサーバー> <優先度>` の順です（`mx mail.example.com. 10`）。
- **`ns_type` は `valuedomain1`（ns1〜5.value-domain.com）か `valuedomain11`
  （ns11〜13.value-domain.com）だけ**が API で扱えます。委任先が他社でも GET は
  `valuedomain11` の内容を返すので、「設定があるから使われている」と判断しないこと。
- `ttl` はゾーン全体に1つです（レコードごとには持てない）。
- 空の `records` を PUT するとゾーンが空になります（実測で受け付けられる）。

## エラーの読み方

- **有効期限が切れたドメインは HTTP 500**（`Error 1 has occurred. <br> <br>` /
  `An error has occurred.`）を返します。サーバー障害ではないので再試行しても直りません。
  `vd` は 500 を再試行しません。
- そのアカウントに無いドメインは HTTP 400 `domainname is invalid.`（404 ではない）。
- キーが無効なときもヘッダーが無いときも HTTP 401 `Authorization error.`。

## お金と取り消し

- 料金が発生するのは `domains register`・`expiration extend`・`transfers create`・
  `servers create`・`servers expiration extend`・`servers resource set`・`valueips create`・
  `valueips expiration extend`。どれも `--yes` が要ります。
- 書き込みは通信エラーでも再送しません。タイムアウトしても処理は完了していることが
  あるので、`vd logs list --order desc` で `request_id` と結果を確かめてから判断します。
- `vd logs` はリクエストとレスポンスの中身（連絡先の住所・メールを含む）を返します。
  会話に貼るときは必要な行だけにしてください。
- `vd domains delete` はアカウントの管理から外すだけ（ドメインは有効期限まで残る）。
  外したドメインはこの CLI から触れなくなります。
- `vd ownership set` は別ユーザーへドメインを譲ります。戻すには相手側の操作が要ります。
