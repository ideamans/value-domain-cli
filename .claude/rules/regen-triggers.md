---
paths:
  - "cmd/*.go"
  - "internal/llmdocs/00-guide.md"
  - "internal/llmdocs/10-pitfalls.md"
  - "internal/llmdocs/20-contact-file.md"
  - "internal/vdapi/*.go"
  - "internal/dnsrec/*.go"
---

# You just touched the source of the embedded LLM reference

If you changed a command, a flag, or a `Short` / `Long` / `Example`, run
`/regen-ai` before finishing so `internal/llmdocs/90-commands.md` matches. CI
regenerates it and fails on a dirty tree.

Do not edit `90-commands.md` directly.

If what you learned was API behaviour that the official documentation
(https://www.value-domain.com/api/doc/domain/) does not state or states wrongly,
it belongs in `10-pitfalls.md` — and, if an agent would get it wrong, in the
`rules` of `context7.json`. That chapter is why this CLI is worth using instead
of curl.
