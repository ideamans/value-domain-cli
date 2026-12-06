// Command gen-llmdocs regenerates the generated chapters of the embedded LLM
// reference. It is run by go generate, and re-run in CI to prove the committed
// artifact still matches the command tree.
package main

import (
	"fmt"
	"os"

	"github.com/ideamans/go-llm-cli-kit/catalog"

	"github.com/ideamans/value-domain-cli/cmd"
)

const outPath = "90-commands.md"

func main() {
	md := catalog.Markdown(cmd.Root(), catalog.Options{
		Title: "コマンドカタログ",
		Intro: "`go generate ./...` が cobra のコマンド定義から生成しています。\n" +
			"手で編集しないこと。直したいときはコマンド定義のほうを直してください。",
		// llm documents itself in 00-guide.md.
		Skip: []string{"llm"},
	})

	if err := os.WriteFile(outPath, []byte(md), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen-llmdocs:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d bytes)\n", outPath, len(md))
}
