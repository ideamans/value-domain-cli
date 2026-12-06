---
name: vd-usage
description: Manage domains, DNS records and nameservers at Value Domain (バリュードメイン, value-domain.com) with the vd CLI — list domains and expiration dates, add or remove a single DNS record without wiping the zone, change nameservers, check or change auto-renewal, renew a domain, get a transfer authcode, search domain availability, manage free DNS zones, Core Server and VALUE-IP. Use when the user mentions Value Domain, バリュードメイン, value-domain.com, or asks to change a DNS record, add a TXT verification record, point a domain somewhere, or check which domains expire soon on a domain registered there.
license: MIT
compatibility: Requires the `vd` binary on PATH — run the vd-install skill if it is missing — and a Value Domain API key in VALUE_DOMAIN_API_KEY or a profile created with `vd configure`.
allowed-tools: Bash(vd:*) Bash(jq:*) Bash(command:*) Bash(dig:*) Read Write
---

# vd-usage

`vd` drives the Value Domain API non-interactively. Results go to stdout,
notices (diffs, which account, request ids) to stderr, errors to stderr with
`Error:` and a non-zero exit.

## 1. Confirm the tool and the credentials

```bash
command -v vd && vd auth status --verify
```

- `command not found` → run the `vd-install` skill, then come back.
- `認証情報: 未設定` → ask the user to set `VALUE_DOMAIN_API_KEY`, or to run
  `pbpaste | vd configure --key-stdin`. The key is issued in the Value Domain
  control panel's API settings. **Never ask for the key in the conversation and
  never echo it back.**
- Note the `認証情報の出どころ` line (`env:…` or `profile:<name>`). If the user has
  several accounts, confirm it is the right one before any write; pass
  `--profile <name>` explicitly.

## 2. The expensive mistakes

- **A DNS PUT replaces the whole zone.** Value Domain stores every record of a
  domain as one text blob. Use `vd dns add` / `vd dns remove` for single
  records — they read, edit and write back, and print a `+`/`-` diff. Never send
  one record through `vd api -X PUT …/dns`: it deletes everything else.
- **Money.** `domains register`, `expiration extend`, `transfers create`,
  `servers create`, `servers expiration extend`, `servers resource set`,
  `valueips create` and `valueips expiration extend` bill the account. They
  refuse to run without `--yes`. Show the `--dry-run` output to the user and get
  explicit agreement in prose before adding `--yes`.
- **Never retry a failed write.** A timed-out renewal may already have been
  charged. Check `vd logs list --order desc --limit 5` first.
- **Value Domain DNS only matters if the domain is delegated to it.** Check
  `vd nameservers get <domain>`; if the nameservers are elsewhere (Sakura,
  Cloudflare…), editing `vd dns` changes nothing visible. `vd dns get` warns
  about this on stderr.

## 3. Pick the command by the question

| The user asks | Command |
| --- | --- |
| "which domains do we have / when do they expire?" | `vd domains list --all` |
| "show the DNS records of X" | `vd dns get X` |
| "add a TXT record for verification" | `vd dns add X txt @ '"token=…"' --dry-run`, then without `--dry-run` |
| "point www to 192.0.2.10" | `vd dns remove X a www` (if present), `vd dns add X a www 192.0.2.10` |
| "rewrite the whole zone" | `vd dns get X --records-only > zone.txt`, edit, `vd dns set X --records-file zone.txt --dry-run` |
| "where is X delegated?" / "move X to Cloudflare" | `vd nameservers get X` / `vd nameservers set X --ns … --ns … --yes` |
| "is auto-renew on?" | `vd autorenew get X` (`autorenew: 1` means it will renew) |
| "renew X" | `vd expiration extend X --years 1 --dry-run` |
| "is example.com available?" | `vd domains search example.com` |
| "give me the authcode to transfer X out" | `vd transferlock set X --lock off`, `vd transferlock get X --reveal` |
| "did my last change go through?" | `vd logs list --order desc --limit 5` |
| an endpoint with no command | `vd api [-X METHOD] /path -q k=v -d '{…}'` |

## 4. Read only the reference you need

```bash
vd llm | sed -n '1,/^# API の罠/p'                                        # guide only
vd llm --format json | jq -r '.[] | select(.file=="10-pitfalls.md") | .body'
vd dns add --help                                                        # one command
```

The reference is written in Japanese because Value Domain is a Japanese
service and its error messages and field descriptions are Japanese.

## 5. Run it, and read the output honestly

- Parse only `--format json`. Text tables truncate cells at 60 characters.
- List JSON carries `paging.max` = **total count**, and `count` = what was
  returned. Without `--all` you only get the API's default page.
- `<domain>` accepts the domain name or the numeric `domainid`.
- `authcode` and dynamic-DNS `password` are masked unless `--reveal`. Do not
  paste revealed values into the conversation unless the user asked for them.
- After a DNS change, confirm with `vd dns get X`, and with `dig` only if the
  domain is delegated to Value Domain (TTL applies).

## Failure modes

| Symptom | Fix |
| --- | --- |
| `command not found: vd` | run the `vd-install` skill |
| `Value Domain の APIキーがありません` | `export VALUE_DOMAIN_API_KEY=…` or `vd configure --key-stdin` |
| `HTTP 401: Authorization error.` | key revoked or wrong account — `vd auth status --verify` |
| `HTTP 400: domainname is invalid.` | domain is not in this account — check `vd domains list --all` and `--profile` |
| `HTTP 500: Error 1 has occurred.` | the domain has expired; retrying will not help |
| `この操作は料金が発生します … --yes` | safety gate — get the user's explicit OK, then add `--yes` |
| `この操作は取り消せません: … DNS 設定を変更（-N行 …）` on `dns set` | the new zone drops records — review the `-` lines on stderr before `--yes` |
| DNS change has no effect | nameservers point elsewhere — `vd nameservers get X` |
| network error on a write | do not re-run; check `vd logs list --order desc` |
| unknown flag | do not guess from memory — `vd <command> --help` or `vd llm` |
