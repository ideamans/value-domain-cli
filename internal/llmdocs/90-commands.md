# コマンドカタログ

`go generate ./...` が cobra のコマンド定義から生成しています。
手で編集しないこと。直したいときはコマンド定義のほうを直してください。

## Global flags

| flag | type | default | description |
| --- | --- | --- | --- |
| `--api-key` | string | — | APIキーを直接指定する。シェル履歴に残るため通常は環境変数 VALUE_DOMAIN_API_KEY を使うこと |
| `--dry-run` | bool | `false` | 書き込み系: 送信する内容を表示するだけで、APIには何も送らない |
| `--format` | string | `text` | 出力形式: text（人間向け）\| json（機械処理はこちら） |
| `--profile` | string | — | 使用するプロファイル名。明示すると環境変数のキーより優先される (env: VD_PROFILE) |
| `--retries` | int | `3` | 読み取りの 429・502・503・504 を再試行する回数（書き込みは429のみ） |
| `--reveal` | bool | `false` | 移管コード（authcode）とダイナミックDNSのパスワードを伏せずに出力する |
| `--timeout` | int | `60` | 1リクエストのタイムアウト秒数 |

## `vd api`

Value Domain API に生のリクエストを送る

解決済みの認証情報で、任意のエンドポイントを直接叩きます。
専用サブコマンドが無いエンドポイントのための逃げ道です。

パスは /v1 を除いた部分（例: /domains）。リクエストボディは JSON で、
-d '{"years":1}'、-d @body.json、-d @-（標準入力）で渡します。

応答は API の封筒（results / paging / request_id）をそのまま出力します。
書き込み（GET 以外）は --dry-run で送信内容を確認でき、送信時は stderr に
どのアカウントで送るかを出します。専用コマンドにある料金・取り消し不能の
確認（--yes）や DNS の差分表示はここには無いので、専用コマンドがあるものは
そちらを使ってください。

```
vd api <path>
```

Example:

```
vd api /domains -q limit=5
  vd api /domains/example.com/dns
  vd api -X PUT /domains/example.com/autorenew -d '{"autorenew_domain":10}' --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `-d`, `--data` | string | — | JSONのリクエストボディ。@file でファイル、@- で標準入力 |
| `-X`, `--method` | string | `GET` | HTTPメソッド（GET / POST / PUT / DELETE） |
| `-q`, `--query` | stringArray | `[]` | クエリパラメータ key=value（複数可） |

## `vd auth`

認証状態を確認する

### `vd auth status`

どの認証情報がどこから使われるかを表示する

解決された認証情報の「出どころ」を表示します。APIキーそのものは出力しません。

何も設定されていなくても動作し、不足しているものを示します（終了コード0）。
--verify を付けると GET /domains?limit=1 を1回だけ呼び、キーが通るかと
管理ドメインの件数を確認します。書き込む前に必ず実行してください。

Example:

```
vd auth status
  vd auth status --verify --format json
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--verify` | bool | `false` | GET /domains を1回呼んで実際に通るか確認する |

## `vd autorenew`

自動更新の設定

自動更新は「全体設定」と「ドメイン個別設定」の組み合わせで決まります。

  --all（autorenew_all。アカウント全体の設定）
     0  自動更新しないA（ドメイン個別設定を優先）
     9  自動更新しないB（ドメイン個別設定を無視）
    10  自動更新するA  （ドメイン個別設定を優先）
    11  自動更新するB  （ドメイン個別設定を無視）
  --domain（autorenew_domain。そのドメインだけの設定）
     0  全体設定に従う
     9  自動更新しない
    10  自動更新する

結果の autorenew（0/1）が、実際に自動更新されるかどうかです。
--all はアカウントの全ドメインに効くので、1ドメインだけ変えたいときは
--domain だけを渡してください。

### `vd autorenew get`

自動更新の設定（1ドメイン）

1ドメインの自動更新の設定 です（GET /domains/{domain}/autorenew）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd autorenew get <domain>
```

Example:

```
vd autorenew get example.com
```

### `vd autorenew list`

自動更新の設定（全ドメイン）

全ドメインの自動更新の設定 です（GET /domains/autorenew）。--all で全件。

Example:

```
vd autorenew list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd autorenew set`

自動更新の設定を変える

自動更新の設定を変えます（PUT /domains/{domain}/autorenew）。

自動更新は「全体設定」と「ドメイン個別設定」の組み合わせで決まります。

  --all（autorenew_all。アカウント全体の設定）
     0  自動更新しないA（ドメイン個別設定を優先）
     9  自動更新しないB（ドメイン個別設定を無視）
    10  自動更新するA  （ドメイン個別設定を優先）
    11  自動更新するB  （ドメイン個別設定を無視）
  --domain（autorenew_domain。そのドメインだけの設定）
     0  全体設定に従う
     9  自動更新しない
    10  自動更新する

結果の autorenew（0/1）が、実際に自動更新されるかどうかです。
--all はアカウントの全ドメインに効くので、1ドメインだけ変えたいときは
--domain だけを渡してください。

```
vd autorenew set <domain>
```

Example:

```
vd autorenew set example.com --domain on
  vd autorenew set example.com --domain off
  vd autorenew set example.com --domain 0      # 全体設定に従う
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | string | — | 全体設定: 0 \| 9 \| 10 \| 11（アカウントの全ドメインに効く） |
| `--domain` | string | — | ドメイン個別設定: on(10) \| off(9) \| inherit(0) |

## `vd configure`

APIキーをプロファイルとして保存する

APIキーを ~/.config/value-domain/ に保存します。

キーは credentials.json（0600）に、それ以外の設定は config.toml に分けて
保存されます。キーは画面に出力されません。

APIキー（Bearer トークン）は Value Domain のコントロールパネルの API 設定で
発行します。コマンドラインに直接書くとシェル履歴に残るので --key-stdin を
推奨します。

保存しなくても、環境変数 VALUE_DOMAIN_API_KEY だけで全コマンドが動きます。
CI やエージェントからはそちらを使ってください。

プロファイルを作っても、--profile を付けない限り環境変数のキーが使われます。
使い分けるときは --profile <名前> か VD_PROFILE=<名前> を明示してください。

Example:

```
# 環境変数のキーを既定プロファイルとして保存
  vd configure

  # 標準入力からキーを渡す（シェル履歴に残らない）
  pbpaste | vd configure --name client-a --key-stdin

  # 複数アカウントを使い分ける
  op read "op://<vault>/<item>/credential" | vd configure --name ideamans --key-stdin --description "自社アカウント"
  vd profiles use ideamans
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--api-base` | string | — | APIのベースURLを上書きする |
| `--default` | bool | `false` | このプロファイルを既定にする |
| `--description` | string | — | どのアカウントかを示すメモ |
| `--key-stdin` | bool | `false` | APIキーを標準入力から読む |
| `--name` | string | — | プロファイル名（既定: default） |

## `vd dns`

Value Domain で取得したドメインのDNSレコード

Value Domain のネームサーバーに置く DNS レコードを扱います。

ns_type（どのネームサーバー群の設定か）:
  valuedomain1   ns1〜ns5.value-domain.com
  valuedomain11  ns11〜ns13.value-domain.com
API で読み書きできるのはこの2つだけです。他社のネームサーバーや gmo / enom
のネームサーバーを使っているドメインでは、GET は valuedomain11 の内容を返し
ますが、それは**実際には使われていない**設定です（vd nameservers get で委任先を確認）。

records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd dns add / remove を使ってください
（現在の設定を読んでから書き戻します）。

### `vd dns add`

レコードを1件足す（他のレコードは保つ）

現在の設定を読み、レコードを1行足して書き戻します。同じ行が既にあれば何もしません。
変更点は stderr に差分（+ / -）で出ます。--dry-run で送信前に確認できます。

値に空白を含むもの（TXT）はクォートしてそのまま渡します。

```
vd dns add <domain> <type> <name> <value...>
```

Example:

```
vd dns add example.com a www 192.0.2.10
  vd dns add example.com txt @ '"google-site-verification=abc123"'
  vd dns add example.com mx mail.example.com. 10 --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ttl` | int | `0` | ゾーンのTTLも変える（秒。ゾーン全体に1つ） |

### `vd dns get`

DNSレコードを表示する

ゾーンの設定を表示します（GET /domains/{domain}/dns）。

records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd dns add / remove を使ってください
（現在の設定を読んでから書き戻します）。

--records-only でレコードの本文だけを出します（ファイルに保存して編集し、set --records-file で戻す用）。

```
vd dns get <domain>
```

Example:

```
vd dns get example.com
  vd dns get example.com --records-only > zone.txt
  vd dns get example.com --format json | jq '.parsed[] | select(.type=="txt")'
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--records-only` | bool | `false` | レコードの本文だけを出力する |

### `vd dns list`

全ドメインのDNS設定

全ドメインの DNS 設定です（GET /domains/dns）。

ns_type（どのネームサーバー群の設定か）:
  valuedomain1   ns1〜ns5.value-domain.com
  valuedomain11  ns11〜ns13.value-domain.com
API で読み書きできるのはこの2つだけです。他社のネームサーバーや gmo / enom
のネームサーバーを使っているドメインでは、GET は valuedomain11 の内容を返し
ますが、それは**実際には使われていない**設定です（vd nameservers get で委任先を確認）。

Example:

```
vd dns list --all --format json
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd dns remove`

レコードを消す（他のレコードは保つ）

現在の設定を読み、一致するレコードを消して書き戻します。

値を渡すとその行だけを消します。値を省くと、そのタイプと名前の行が1つだけの
ときに消し、複数あるときは止まります（全部消すなら --all）。

```
vd dns remove <domain> <type> <name> [<value...>]
```

Example:

```
vd dns remove example.com a www 192.0.2.10
  vd dns remove example.com txt _old --all --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 値を省いたとき、一致する行をすべて消す |

### `vd dns set`

ゾーン全体を差し替える

レコードを、渡したファイルの中身に丸ごと差し替えます（PUT /domains/{domain}/dns）。

records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd dns add / remove を使ってください
（現在の設定を読んでから書き戻します）。

差分は stderr に出ます。**消える行が1行でもあると --yes が要ります。**
--dry-run で差分を見てから送ってください。

```
vd dns set <domain>
```

Example:

```
vd dns get example.com --records-only > zone.txt
  # zone.txt を編集
  vd dns set example.com --records-file zone.txt --dry-run
  vd dns set example.com --records-file zone.txt --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ns-type` | string | — | valuedomain1 \| valuedomain11（省くと現在の値） |
| `--records-file` | string | — | レコードのファイル（- で標準入力） |
| `--ttl` | int | `0` | TTL（秒。省くと現在の値） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd dnssec`

DNSSEC（DSレコード）

レジストリに登録した DS レコード。

### `vd dnssec get`

DNSSEC（DSレコード）（1ドメイン）

1ドメインのDNSSEC（DSレコード） です（GET /domains/{domain}/dnssec）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd dnssec get <domain>
```

Example:

```
vd dnssec get example.com
```

### `vd dnssec list`

DNSSEC（DSレコード）（全ドメイン）

全ドメインのDNSSEC（DSレコード） です（GET /domains/dnssec）。--all で全件。

Example:

```
vd dnssec list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd dnssec set`

DSレコードを登録し直す

レジストリに登録する DS レコードを、渡したものに丸ごと差し替えます
（PUT /domains/{domain}/dnssec）。

--ds-file には次の形の JSON 配列を渡します（空配列 [] で DNSSEC を外す）:

  [{"keytag": 12345, "alg": 13, "digesttype": 2, "digest": "ABCDEF…"}]

DS を間違えると、検証するリゾルバからそのドメインが引けなくなります。
DNSKEY と一致していることを確かめてから送ってください。

```
vd dnssec set <domain>
```

Example:

```
vd dnssec set example.com --ds-file ds.json --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ds-file` | string | — | DSレコードのJSON配列ファイル（- で標準入力） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd domains`

ドメインの一覧・詳細・新規登録・空き検索

### `vd domains delete`

ドメインをアカウントの管理から外す

ドメインをアカウントの管理から外します（DELETE /domains/{domain}）。
ドメインそのものは有効期限まで失効しませんが、この CLI からもコントロール
パネルからも触れなくなります。--yes が要ります。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd domains delete <domain>
```

Example:

```
vd domains delete old-site.com --dry-run
  vd domains delete old-site.com --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd domains get`

ドメインの詳細（状態・ネームサーバー・Whois連絡先）

ドメインの詳細です（GET /domains/{domain}）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

有効期限切れのドメインは HTTP 500「Error 1 has occurred.」になります。

```
vd domains get <domain>
```

Example:

```
vd domains get example.com
```

### `vd domains list`

管理しているドメインの一覧

アカウントで管理しているドメインの一覧です（GET /domains）。

既定ではAPIの既定件数だけ返ります。全件が要るときは --all を付けてください。
json の paging.max は「総件数」です（ページ数ではありません）。

Example:

```
vd domains list --all
  vd domains list --all --format json | jq -r '.results[].domainname'
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd domains register`

ドメインを新規登録する（料金が発生する）

ドメインを新規に取得します（POST /domains）。**料金が発生し、取り消せません。**
--yes が無いと実行しません。まず --dry-run で送信内容を確かめてください。

空きは事前に vd domains search で確かめます。レジストラは GMO だけです。
連絡先は --contact-file に JSON で渡します（形は vd llm の「連絡先ファイル」）。

```
vd domains register <domain>
```

Example:

```
vd domains search my-new-site.com
  vd domains register my-new-site.com --years 1 --ns ns1.value-domain.com --ns ns2.value-domain.com \
    --whois-proxy on --contact-file contact.json --dry-run
  vd domains register my-new-site.com ... --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--contact-file` | string | — | 連絡先のJSONファイル（- で標準入力） |
| `--ns` | stringArray | `[]` | ネームサーバー（複数回指定） |
| `--whois-proxy` | string | `on` | Whois代行: on \| off |
| `--years` | int | `1` | 登録年数（1〜10） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd domains search`

ドメインの空き状況を調べる

ドメインが取得できるかを調べます（GET /domainsearch）。複数まとめて渡せます。

status が "210 Domain name available" なら空き、"211 Domain name not available"
なら取得済みです。json には available（true/false）を足してあります。
日本語ドメインは Punycode（xn--…）で渡してください。

```
vd domains search <domain>...
```

Example:

```
vd domains search my-new-site.com my-new-site.jp
  vd domains search my-new-site.com --format json | jq '.results[] | select(.available)'
```

## `vd dynamicdns`

ダイナミックDNS

ダイナミックDNSの有効／無効と更新用URL。password は --reveal を付けたときだけ表示します。

### `vd dynamicdns get`

ダイナミックDNS（1ドメイン）

1ドメインのダイナミックDNS です（GET /domains/{domain}/dynamicdns）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd dynamicdns get <domain>
```

Example:

```
vd dynamicdns get example.com
```

### `vd dynamicdns list`

ダイナミックDNS（全ドメイン）

全ドメインのダイナミックDNS です（GET /domains/dynamicdns）。--all で全件。

Example:

```
vd dynamicdns list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd dynamicdns set`

ダイナミックDNSを有効／無効にする

ダイナミックDNSを切り替えます（PUT /domains/{domain}/dynamicdns）。
パスワードを変えるときは --password-stdin で標準入力から渡します（画面とシェル履歴に残さないため）。

```
vd dynamicdns set <domain>
```

Example:

```
vd dynamicdns set example.com --enable on
  pbpaste | vd dynamicdns set example.com --enable on --password-stdin
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--enable` | string | — | on \| off |
| `--password-stdin` | bool | `false` | 新しいパスワードを標準入力から読む |

## `vd expiration`

有効期限

ドメインの有効期限の確認と延長（更新）。

### `vd expiration extend`

有効期限を延長する（料金が発生する）

ドメインを更新して有効期限を延ばします（PUT /domains/{domain}/expiration）。
**料金が発生し、取り消せません。** --yes が要ります。

延長できる年数は 1〜9 で、ドメインの最大更新可能年数を超えるとエラーです。
通信が途中で切れても再送しません（二重に課金されるのを避けるため）。
そのときは vd logs list で実際に処理されたかを確かめてください。

```
vd expiration extend <domain>
```

Example:

```
vd expiration extend example.com --years 1 --dry-run
  vd expiration extend example.com --years 1 --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--years` | int | `1` | 延長する年数（1〜9） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd expiration get`

有効期限（1ドメイン）

1ドメインの有効期限 です（GET /domains/{domain}/expiration）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd expiration get <domain>
```

Example:

```
vd expiration get example.com
```

### `vd expiration list`

有効期限（全ドメイン）

全ドメインの有効期限 です（GET /domains/expiration）。--all で全件。

Example:

```
vd expiration list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

## `vd freedns`

無料ネームサーバー（他社で取ったドメインのDNS）

他社で取得したドメインを Value Domain のネームサーバーで運用するための無料ネームサーバーです。
レコードの書式は vd dns と同じです（ns_type はありません）。

### `vd freedns add`

レコードを1件足す（他のレコードは保つ）

現在の設定を読み、レコードを1行足して書き戻します。同じ行が既にあれば何もしません。
変更点は stderr に差分（+ / -）で出ます。--dry-run で送信前に確認できます。

値に空白を含むもの（TXT）はクォートしてそのまま渡します。

```
vd freedns add <domain> <type> <name> <value...>
```

Example:

```
vd freedns add example.com a www 192.0.2.10
  vd freedns add example.com txt @ '"google-site-verification=abc123"'
  vd freedns add example.com mx mail.example.com. 10 --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ttl` | int | `0` | ゾーンのTTLも変える（秒。ゾーン全体に1つ） |

### `vd freedns create`

他社で取ったドメインを無料ネームサーバーに仮登録する

他社管理のドメインを Value Domain の無料ネームサーバーで使うための仮登録です
（POST /freedns/{domain}）。仮登録の後、選んだ方法で所有者の認証（本登録）が要ります。

--auth（所有者の認証方法）: RFD_TXT（TXTレコード）/ RFD_MAIL（メール）/
RFD_WEB（ウェブ）/ RFD_NS（ネームサーバー）

```
vd freedns create <domain>
```

Example:

```
vd freedns create example.org --auth RFD_TXT
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--auth` | string | `RFD_TXT` | 所有者の認証方法 |

### `vd freedns delete`

無料ネームサーバーのゾーンを消す

無料ネームサーバーからゾーンを消します（DELETE /freedns/{domain}）。レコードはすべて失われます。--yes が要ります。

```
vd freedns delete <domain>
```

Example:

```
vd freedns delete example.org --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd freedns get`

DNSレコードを表示する

ゾーンの設定を表示します（GET /freedns/{domain}）。

records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd freedns add / remove を使ってください
（現在の設定を読んでから書き戻します）。

--records-only でレコードの本文だけを出します（ファイルに保存して編集し、set --records-file で戻す用）。

```
vd freedns get <domain>
```

Example:

```
vd freedns get example.com
  vd freedns get example.com --records-only > zone.txt
  vd freedns get example.com --format json | jq '.parsed[] | select(.type=="txt")'
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--records-only` | bool | `false` | レコードの本文だけを出力する |

### `vd freedns list`

無料ネームサーバーのゾーン一覧

無料ネームサーバーに登録したゾーンの一覧です（GET /freedns）。

Example:

```
vd freedns list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd freedns ownership`

無料ネームサーバーのゾーンの所有者

#### `vd freedns ownership get`

ゾーンの所有者（1件）

GET /freedns/{domain}/localtransfer

```
vd freedns ownership get <domain>
```

Example:

```
vd freedns ownership get example.org
```

#### `vd freedns ownership list`

ゾーンの所有者（全件）

GET /freedns/localtransfer

Example:

```
vd freedns ownership list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

#### `vd freedns ownership set`

ゾーンを別の Value Domain ユーザーへ譲る

無料ネームサーバーのゾーンの所有権を別ユーザーへ移します（PUT /freedns/{domain}/localtransfer）。--yes が要ります。

```
vd freedns ownership set <domain>
```

Example:

```
vd freedns ownership set example.org --username other-user --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--message` | string | — | 譲り先に表示するメッセージ |
| `--username` | string | — | 譲り先の Value Domain ユーザー名 |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd freedns remove`

レコードを消す（他のレコードは保つ）

現在の設定を読み、一致するレコードを消して書き戻します。

値を渡すとその行だけを消します。値を省くと、そのタイプと名前の行が1つだけの
ときに消し、複数あるときは止まります（全部消すなら --all）。

```
vd freedns remove <domain> <type> <name> [<value...>]
```

Example:

```
vd freedns remove example.com a www 192.0.2.10
  vd freedns remove example.com txt _old --all --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 値を省いたとき、一致する行をすべて消す |

### `vd freedns set`

ゾーン全体を差し替える

レコードを、渡したファイルの中身に丸ごと差し替えます（PUT /freedns/{domain}）。

records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd freedns add / remove を使ってください
（現在の設定を読んでから書き戻します）。

差分は stderr に出ます。**消える行が1行でもあると --yes が要ります。**
--dry-run で差分を見てから送ってください。

```
vd freedns set <domain>
```

Example:

```
vd freedns get example.com --records-only > zone.txt
  # zone.txt を編集
  vd freedns set example.com --records-file zone.txt --dry-run
  vd freedns set example.com --records-file zone.txt --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--records-file` | string | — | レコードのファイル（- で標準入力） |
| `--ttl` | int | `0` | TTL（秒。省くと現在の値） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd logs`

APIリクエストの履歴

### `vd logs get`

APIリクエストを1件表示

GET /logs/{request_id}。request_id は各コマンドが stderr に出すもの、または vd logs list のもの。

```
vd logs get <request_id>
```

Example:

```
vd logs get 2026120612345678901234567V
```

### `vd logs list`

APIリクエストの履歴

このアカウントで送った API リクエストの履歴です（GET /logs）。

書き込みの通信が途中で切れたとき、実際に処理されたかをここで確かめます
（この CLI は二重課金を避けるため書き込みを再送しません）。json には
リクエストとレスポンスの中身も入ります。

Example:

```
vd logs list --limit 20
  vd logs list --order desc --limit 5 --format json
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

## `vd nameservers`

ネームサーバー

ドメインのネームサーバー（委任先）。DNSレコードは vd dns。

### `vd nameservers get`

ネームサーバー（1ドメイン）

1ドメインのネームサーバー です（GET /domains/{domain}/nameserver）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd nameservers get <domain>
```

Example:

```
vd nameservers get example.com
```

### `vd nameservers list`

ネームサーバー（全ドメイン）

全ドメインのネームサーバー です（GET /domains/nameserver）。--all で全件。

Example:

```
vd nameservers list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd nameservers set`

ネームサーバーを差し替える

ドメインのネームサーバーを、渡したものに丸ごと差し替えます
（PUT /domains/{domain}/nameserver）。

これが変わると、そのドメインの名前解決の先が変わります。Value Domain の
DNS 設定（vd dns）が効くのは、ここが ns1〜5.value-domain.com（ns_type
valuedomain1）か ns11〜13.value-domain.com（valuedomain11）のときだけです。
--dry-run で現在の値との差を確認してから送ってください。--yes が要ります。

```
vd nameservers set <domain>
```

Example:

```
vd nameservers set example.com --ns ns1.value-domain.com --ns ns2.value-domain.com --ns ns3.value-domain.com --dry-run
  vd nameservers set example.com --ns ns1.value-domain.com --ns ns2.value-domain.com --ns ns3.value-domain.com --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ns` | stringArray | `[]` | ネームサーバー（複数回指定、またはカンマ区切り） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd ownership`

ドメインの所有者

ドメインの所有ユーザー（API の localtransfer）。

### `vd ownership get`

ドメインの所有者（1ドメイン）

1ドメインのドメインの所有者 です（GET /domains/{domain}/localtransfer）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd ownership get <domain>
```

Example:

```
vd ownership get example.com
```

### `vd ownership list`

ドメインの所有者（全ドメイン）

全ドメインのドメインの所有者 です（GET /domains/localtransfer）。--all で全件。

Example:

```
vd ownership list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd ownership set`

ドメインを別の Value Domain ユーザーへ譲る

ドメインの所有権を別の Value Domain ユーザーへ移します
（PUT /domains/{domain}/localtransfer。ユーザー間移動）。

移したドメインは、このアカウントからは操作できなくなります。--yes が要ります。

```
vd ownership set <domain>
```

Example:

```
vd ownership set example.com --username other-user --message "引き継ぎ分です" --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--message` | string | — | 譲り先に表示するメッセージ |
| `--username` | string | — | 譲り先の Value Domain ユーザー名 |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd privatens`

プライベートネームサーバー（ドメイン配下のネームサーバー）

### `vd privatens create`

プライベートネームサーバーを登録する

POST /domains/{domain}/privatenameserver。IPアドレスは --ipv4 か --ipv6 のどちらか一方だけです。

```
vd privatens create <domain> <hostname>
```

Example:

```
vd privatens create example.com ns1.example.com --ipv4 192.0.2.53
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--ipv4` | string | — | IPv4アドレス |
| `--ipv6` | string | — | IPv6アドレス |

### `vd privatens delete`

プライベートネームサーバーを削除する

DELETE /domains/{domain}/privatenameserver/{hostname}。どこかのドメインがこのホストに委任していると、そのドメインが引けなくなります。--yes が要ります。

```
vd privatens delete <domain> <hostname>
```

Example:

```
vd privatens delete example.com ns1.example.com --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd privatens get`

プライベートネームサーバーを1件表示

GET /domains/{domain}/privatenameserver/{hostname}

```
vd privatens get <domain> <hostname>
```

Example:

```
vd privatens get example.com ns1.example.com
```

### `vd privatens list`

ドメインに登録したプライベートネームサーバーの一覧

GET /domains/{domain}/privatenameserver。ns1.example.com のようにドメイン配下に置くネームサーバー（グルーレコード）です。

```
vd privatens list <domain>
```

Example:

```
vd privatens list example.com
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

## `vd profiles`

保存済みプロファイルを操作する

### `vd profiles list`

プロファイルの一覧を表示する

### `vd profiles remove`

プロファイルとそのAPIキーを手元から削除する（Value Domain 側のキーは失効しない）

```
vd profiles remove <profile>
```

### `vd profiles use`

既定プロファイルを切り替える

```
vd profiles use <profile>
```

## `vd servers`

コアサーバー（Value Domain のレンタルサーバー）

### `vd servers autorenew`

サーバーの自動更新

#### `vd servers autorenew get`

サーバーの自動更新設定

GET /coreservers/{webid}/autorenew

```
vd servers autorenew get <webid>
```

Example:

```
vd servers autorenew get 123456
```

#### `vd servers autorenew list`

全サーバーの自動更新設定

GET /coreservers/autorenew

Example:

```
vd servers autorenew list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

#### `vd servers autorenew set`

サーバーの自動更新の設定を変える

PUT /coreservers/{webid}/autorenew。値の意味はドメインと同じです（vd autorenew --help）。--server は on(10) / off(9) / inherit(0)、--all は 0 / 9 / 10 / 11。

```
vd servers autorenew set <webid>
```

Example:

```
vd servers autorenew set 123456 --server on
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | string | — | 全体設定: 0 \| 9 \| 10 \| 11（全サーバーに効く） |
| `--server` | string | — | サーバー個別設定: on \| off \| inherit |

### `vd servers create`

サーバーを新しく作る（料金が発生する）

サーバーアカウントを構築します（POST /coreservers）。**料金が発生します。** --yes が要ります。
<webname> は「アカウント名@サーバー」（例: example@b11.coreserver.jp）。

```
vd servers create <webname>
```

Example:

```
vd servers create example@b11.coreserver.jp --domain example.com --www on --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--domain` | string | — | 初期設定するドメイン名 |
| `--wordpress` | string | — | WordPress を初期インストールするか: on \| off |
| `--www` | string | — | ドメインに www を付けるか: on \| off |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd servers expiration`

サーバーの有効期限

#### `vd servers expiration extend`

サーバーの有効期限を延長する（料金が発生する）

PUT /coreservers/{webid}/expiration。**料金が発生します。** --yes が要ります。通信が切れても再送しません（vd logs list で確認）。

```
vd servers expiration extend <webid>
```

Example:

```
vd servers expiration extend 123456 --months 12 --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--months` | int | `1` | 延長する月数 |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

#### `vd servers expiration get`

サーバーの有効期限

GET /coreservers/{webid}/expiration

```
vd servers expiration get <webid>
```

Example:

```
vd servers expiration get 123456
```

#### `vd servers expiration list`

全サーバーの有効期限

GET /coreservers/expiration

Example:

```
vd servers expiration list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd servers get`

サーバーの詳細

GET /coreservers/{webid}。<webid> はサーバーID でも webname（example@b11.coreserver.jp）でも構いません。

```
vd servers get <webid>
```

Example:

```
vd servers get 123456
```

### `vd servers list`

サーバー（コアサーバー）の一覧

GET /coreservers

Example:

```
vd servers list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd servers resource`

サーバーのリソース割当

#### `vd servers resource get`

サーバーのリソース割当

GET /coreservers/{webid}/resource

```
vd servers resource get <webid>
```

Example:

```
vd servers resource get 123456
```

#### `vd servers resource set`

サーバーのリソース割当を変える（料金が発生しうる）

PUT /coreservers/{webid}/resource。--type はリソース名（disk_quota・db_num・ftp_num など。
vd servers resource get の項目名）、--num は割当数です。増やすと料金が発生しうるため --yes が要ります。

```
vd servers resource set <webid>
```

Example:

```
vd servers resource set 123456 --type disk_quota --num 200 --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--num` | int | `0` | 割当数 |
| `--type` | string | — | リソース名（disk_quota など） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

## `vd transferlock`

移管ロック

移管ロックと移管コード（authcode）。authcode は --reveal を付けたときだけ表示します。

### `vd transferlock get`

移管ロック（1ドメイン）

1ドメインの移管ロック です（GET /domains/{domain}/transferlock）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd transferlock get <domain>
```

Example:

```
vd transferlock get example.com
```

### `vd transferlock list`

移管ロック（全ドメイン）

全ドメインの移管ロック です（GET /domains/transferlock）。--all で全件。

Example:

```
vd transferlock list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd transferlock set`

移管ロックを有効／無効にする

移管ロックを切り替えます（PUT /domains/{domain}/transferlock）。

off にすると、移管コード（authcode）を知っている人が他社へ移管できる状態に
なります。他社へ移す直前だけ off にし、終わったら on に戻してください。

```
vd transferlock set <domain>
```

Example:

```
vd transferlock set example.com --lock on
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--lock` | string | — | on \| off |

## `vd transfers`

他社から Value Domain への移管申請

### `vd transfers create`

他社から Value Domain への移管を申請する（料金が発生する）

他社で管理しているドメインを Value Domain へ移管する申請です
（POST /domains/{domain}/transfer）。**移管料金が発生します。** --yes が要ります。

移管コード（authcode）は移管元のレジストラで取得し、--authcode-stdin で
標準入力から渡してください（シェル履歴に残さないため）。移管元で移管ロックを
外しておく必要があります。

```
vd transfers create <domain>
```

Example:

```
pbpaste | vd transfers create example.com --authcode-stdin --ns ns1.value-domain.com --ns ns2.value-domain.com --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--authcode` | string | — | 移管コード（シェル履歴に残るので --authcode-stdin を推奨） |
| `--authcode-stdin` | bool | `false` | 移管コードを標準入力から読む |
| `--contact-file` | string | — | 連絡先のJSONファイル（- で標準入力） |
| `--ns` | stringArray | `[]` | 移管後のネームサーバー（複数回指定） |
| `--whois-proxy` | string | — | Whois代行: on \| off |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd transfers delete`

移管申請を取り下げる

移管申請を取り下げます（DELETE /domains/{domain}/transfer/{transferorderid}）。--yes が要ります。

```
vd transfers delete <domain> <transferorderid>
```

Example:

```
vd transfers delete example.com GMO-XXXXXXXX --yes
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd transfers get`

移管申請を1件表示

GET /domains/{domain}/transfer/{transferorderid}

```
vd transfers get <domain> <transferorderid>
```

Example:

```
vd transfers get example.com GMO-XXXXXXXX
```

### `vd transfers list`

移管申請の一覧

他社から Value Domain への移管申請の一覧です。
--domain を付けるとそのドメインの申請だけ（GET /domains/{domain}/transfer）、
付けなければアカウント全体（GET /domains/transfer）。

status: STAY（処理中）/ SUCCESS / CANCELED / FAILED。失敗理由は failurereason。

Example:

```
vd transfers list
  vd transfers list --domain example.com
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--domain` | string | — | このドメインの申請だけを出す |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

## `vd valueips`

VALUE-IP（コアサーバーと組み合わせるサービス）

### `vd valueips create`

VALUE-IP を申し込む（料金が発生する）

POST /valueips。--server にサーバー（webid か webname）、--region に JP か WR。**料金が発生します。** --yes が要ります。

Example:

```
vd valueips create --server example@b11.coreserver.jp --region JP --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--region` | string | `JP` | JP \| WR |
| `--server` | stringArray | `[]` | 対象サーバー（複数回指定） |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

### `vd valueips expiration`

VALUE-IP の有効期限

#### `vd valueips expiration extend`

VALUE-IP の有効期限を延長する（料金が発生する）

PUT /valueips/{vipid}/expiration。**料金が発生します。** --yes が要ります。

```
vd valueips expiration extend <vipid>
```

Example:

```
vd valueips expiration extend 1234 --months 12 --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--months` | int | `1` | 延長する月数 |
| `--yes` | bool | `false` | 料金が発生する・取り消せない操作を確認なしで実行する |

#### `vd valueips expiration get`

VALUE-IP の有効期限

GET /valueips/{vipid}/expiration

```
vd valueips expiration get <vipid>
```

Example:

```
vd valueips expiration get 1234
```

#### `vd valueips expiration list`

全 VALUE-IP の有効期限

GET /valueips/expiration

Example:

```
vd valueips expiration list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd valueips get`

VALUE-IP の詳細

GET /valueips/{vipid}

```
vd valueips get <vipid>
```

Example:

```
vd valueips get 1234
```

### `vd valueips list`

VALUE-IP の一覧

GET /valueips

Example:

```
vd valueips list
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd valueips purge-cache`

VALUE-IP のキャッシュを消す

DELETE /valueips/{vipid}/cache。

```
vd valueips purge-cache <vipid>
```

Example:

```
vd valueips purge-cache 1234
```

### `vd valueips set`

VALUE-IP の割り当て（サーバー・ドメイン・SSL）を変える

PUT /valueips/{vipid}/setting。--webid と --domain は必須です。

```
vd valueips set <vipid>
```

Example:

```
vd valueips set 1234 --webid 123456 --domain example.com --ssl on --certid 9999
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--certid` | string | — | 証明書ID |
| `--domain` | string | — | ドメイン名 |
| `--ssl` | string | — | SSL: on \| off |
| `--webid` | string | — | サーバー（webid か webname） |

## `vd whois`

Whois情報

Whois代行の有無と連絡先（registrant / admin / tech / billing）。

### `vd whois get`

Whois情報（1ドメイン）

1ドメインのWhois情報 です（GET /domains/{domain}/whois）。

<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。

```
vd whois get <domain>
```

Example:

```
vd whois get example.com
```

### `vd whois list`

Whois情報（全ドメイン）

全ドメインのWhois情報 です（GET /domains/whois）。--all で全件。

Example:

```
vd whois list --all
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--all` | bool | `false` | 全ページをたどって全件を取得する |
| `--limit` | int | `0` | 1ページの件数（既定はAPIに任せる） |
| `--order` | string | — | 並び順: asc \| desc |
| `--page` | int | `0` | ページ番号（1始まり） |

### `vd whois set`

Whois代行と連絡先を変える

Whois代行（whois_proxy）と登録者などの連絡先を変えます（PUT /domains/{domain}/whois）。

変えないものは渡さないでください。--whois-proxy を省くと代行設定は送らず、
--contact-file を省くと連絡先は送りません。連絡先の形は vd llm の「連絡先ファイル」。

```
vd whois set <domain>
```

Example:

```
vd whois set example.com --whois-proxy on
  vd whois set example.com --contact-file contact.json --dry-run
```

| flag | type | default | description |
| --- | --- | --- | --- |
| `--contact-file` | string | — | 連絡先のJSONファイル（- で標準入力） |
| `--whois-proxy` | string | — | Whois代行: on \| off |
