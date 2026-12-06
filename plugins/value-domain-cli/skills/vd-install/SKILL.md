---
name: vd-install
description: Make the vd command (the ideamans Value Domain / バリュードメイン API CLI) available, installing it only if it is missing. Use when another skill reports that `vd` is not on PATH, or when the user asks to install, update or upgrade the Value Domain CLI. Prefers an already-installed binary, then the latest GitHub release, then a build from source with go install.
license: MIT
compatibility: Requires curl (or wget) and tar to install from a release, or a Go toolchain for the source fallback. Standalone — does not need vd to be present already. Installs from the public repository github.com/ideamans/value-domain-cli, so no GitHub authentication is needed.
allowed-tools: Bash(curl:*) Bash(wget:*) Bash(tar:*) Bash(unzip:*) Bash(go:*) Bash(uname:*) Bash(command:*) Bash(which:*) Bash(mkdir:*) Bash(mv:*) Bash(cp:*) Bash(rm:*) Bash(chmod:*) Bash(ls:*) Bash(test:*) Bash(echo:*) Read
---

# vd-install

Make the `vd` command usable, doing the least work that achieves it.

## Route 1 — an existing installation on PATH

```bash
command -v vd && vd --version
```

If that resolves, **use it and stop here.** Do not check for a newer release —
it costs an API call and the user did not ask for an upgrade.

Two checks before trusting the hit:

- **It is the right tool.** `vd` is a very short name and other programs use it.
  `vd llm | head -1` must read
  `# vd — バリュードメイン API CLI（AIエージェント向けリファレンス）`. If something
  else owns the name, tell the user and use an explicit path to this binary
  rather than shadowing theirs.
- **It is recent enough.** If `vd llm` is not a known command, it is either the
  wrong tool or too old. Continue to route 2.

Continue past this section only when the command is missing, is the wrong tool,
is too old, or the user explicitly asked to update.

## Route 2 — the latest GitHub release

The repository is public, so no authentication is needed.

```bash
VERSION=$(curl -fsSL https://api.github.com/repos/ideamans/value-domain-cli/releases/latest \
  | grep '"tag_name"' | head -1 | cut -d'"' -f4)   # e.g. v0.1.0
```

**The archive is named after the goreleaser project, `value-domain`** — not the
repository (`value-domain-cli`) and not the binary (`vd`):

```
value-domain_<version-without-v>_<os>_<arch>.tar.gz
```

`<os>` is `darwin`, `linux` or `windows` (lowercase); `<arch>` is `amd64` or
`arm64`, so `uname -m` reporting `x86_64` maps to `amd64`. Windows ships a
`.zip`. The binary inside the archive is `vd`.

```bash
OS=$(uname -s | tr '[:upper:]' '[:lower:]')            # darwin | linux
ARCH=$(uname -m); [ "$ARCH" = "x86_64" ] && ARCH=amd64  # amd64 | arm64
curl -fsSL -o /tmp/value-domain.tar.gz \
  "https://github.com/ideamans/value-domain-cli/releases/download/${VERSION}/value-domain_${VERSION#v}_${OS}_${ARCH}.tar.gz"
```

If the download 404s, list the actual assets rather than retrying variations:

```bash
curl -fsSL https://api.github.com/repos/ideamans/value-domain-cli/releases/latest | grep '"name"'
```

### Install onto PATH

```bash
mkdir -p /tmp/value-domain && tar -xzf /tmp/value-domain.tar.gz -C /tmp/value-domain
mkdir -p ~/.local/bin && mv /tmp/value-domain/vd ~/.local/bin/ && chmod +x ~/.local/bin/vd
```

Prefer the first writable directory already on PATH — `~/.local/bin`, then
`/usr/local/bin`. Two things not to do on your own initiative:

- If nothing on PATH is writable, leave the binary in `/tmp`, print the exact
  `sudo mv` command and let the user run it. Do not run `sudo` yourself.
- If `~/.local/bin` is not on PATH, give the user the line to add to their shell
  profile. Do not edit the profile for them.

## Route 3 — build from source

Needs a Go toolchain and compiles rather than downloads, so it is the last
resort. Note the `/cmd/vd` suffix; installing the module root builds nothing.

```bash
go install github.com/ideamans/value-domain-cli/cmd/vd@latest
```

The binary lands in `$(go env GOPATH)/bin` and is named `vd`.

## Verify

```bash
vd --version
vd llm | head -3
```

Report which route was taken, the version and the install path.

Then say what is still needed: `vd` cannot do anything without a Value Domain
API key. Tell the user to set it rather than letting the first command fail:

```bash
export VALUE_DOMAIN_API_KEY=…     # issued in the Value Domain control panel (API settings)
vd auth status --verify
```

**Never ask the user to paste the key into the conversation** — it would persist
in the transcript.
