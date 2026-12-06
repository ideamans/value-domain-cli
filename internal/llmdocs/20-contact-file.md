# 連絡先ファイル（--contact-file）

`vd domains register`・`vd whois set`・`vd transfers create` は、Whois の連絡先を JSON
ファイルで受け取ります（`-` で標準入力）。値はすべて**半角英数字（ローマ字）**です。

1人分だけを書くと、登録者・管理者・技術担当・請求先の4つすべてに同じものを使います。

```json
{
  "firstname": "Taro",
  "lastname": "Yamada",
  "organization": "Example Inc.",
  "country": "JP",
  "postalcode": "530-0011",
  "state": "Osaka",
  "city": "Osaka-shi Kita-ku",
  "address1": "3-1 Ofuka-cho",
  "address2": "Example Tower 23F",
  "email": "domains@example.com",
  "phone": "+81.612345678",
  "fax": ""
}
```

役割ごとに変えるときは、4つすべてを書きます（1つでも欠けるとエラー）。

```json
{
  "registrant": { "firstname": "...", "email": "...", "...": "..." },
  "admin":      { "...": "..." },
  "tech":       { "...": "..." },
  "billing":    { "...": "..." }
}
```

| キー | 意味 |
| --- | --- |
| `organization` | 組織名。個人なら `personal` |
| `country` | ISO 3166 の2文字（`JP`） |
| `postalcode` | ハイフンあり（`530-0011`） |
| `state` | 都道府県（JIS X 0401 のローマ字。`Osaka`・`Tokyo`） |
| `phone` / `fax` | `+81.` に続けて市外局番の先頭0を除いた番号 |

Whois 代行（`--whois-proxy on`）を使うと、公開される Whois は Value Domain の代理名義に
なりますが、この連絡先はレジストラに登録されます。実在する連絡先を書いてください。
