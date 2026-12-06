# Generated artifacts — do not hand-edit

| Generated file | Source of truth |
| --- | --- |
| `internal/llmdocs/90-commands.md` | the cobra command definitions in `cmd/*.go`, rendered by `internal/gen-llmdocs` |

Hand-written and safe to edit:

- `internal/llmdocs/00-guide.md` — ground rules, credentials, which command for which question, workflows
- `internal/llmdocs/10-pitfalls.md` — API behaviour measured against the live API (differs from the official docs)
- `internal/llmdocs/20-contact-file.md` — the JSON shape of `--contact-file`
- `plugins/value-domain-cli/skills/*/SKILL.md`
- `context7.json` (`rules`)

Editing a generated file is always wrong: the next `go generate ./...`
overwrites it, and CI fails on the stale diff in the meantime. To improve the
catalog, improve the command's `Short` / `Long` / `Example` instead.

Regenerate with `/regen-ai`, or `go generate ./... && go test ./...`.
