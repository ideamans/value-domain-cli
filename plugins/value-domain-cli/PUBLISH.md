# Publishing the value-domain-cli plugin

## Before every release

1. `go generate ./...` — regenerate `internal/llmdocs/90-commands.md`, commit
   any diff.
2. `go test ./...` — includes `TestPluginSkills`, which enforces that
   `plugin.json.version` equals `PluginVersion` in `cmd/root.go` and that the
   SKILL.md frontmatter stays within the Agent Skills standard.
3. `claude plugin validate plugins/value-domain-cli`.
4. Bump `PluginVersion` and `plugin.json.version` together, in the same commit
   as the release tag. The release workflow refuses a mismatched tag.

## Registering in the marketplace (first release only)

Add to `.claude-plugin/marketplace.json` in `ideamans/claude-public-plugins`:

```json
{
  "name": "value-domain-cli",
  "source": {
    "source": "git-subdir",
    "url": "https://github.com/ideamans/value-domain-cli.git",
    "path": "plugins/value-domain-cli"
  }
}
```

Use the `marketplace-register` skill — public repositories go to
`claude-public-plugins`. **A plugin nobody registered is a plugin nobody has.**

## Verifying the published result

```
/plugin marketplace add ideamans/claude-public-plugins
/plugin install value-domain-cli@ideamans-plugins
/vd-usage
```

Other hosts install the same files directly:

```bash
gh skill install ideamans/value-domain-cli/plugins/value-domain-cli/skills/vd-usage --agent copilot
```

## context7

The repository is public and carries `context7.json`. Register it once after
the first tag: `POST https://context7.com/api/v2/add/repo/github` with
`CONTEXT7_API_KEY`, or the web form at <https://context7.com/add-library>.
