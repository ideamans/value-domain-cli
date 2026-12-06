// Package cmd assembles the vd command tree.
//
// Commands parse flags and format output; they never build HTTP requests by
// hand. Everything that talks to Value Domain lives in internal/vdapi.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// PluginVersion is the released version of this CLI. It is also the version
// recorded in plugins/value-domain-cli/.claude-plugin/plugin.json — a test
// enforces that the two agree, and the release workflow enforces that both
// agree with the git tag. Bump it in the same commit as the tag.
const PluginVersion = "0.1.0"

var (
	profileFlag string
	apiKeyFlag  string
	formatFlag  string
	dryRun      bool
	assumeYes   bool
	revealFlag  bool
	timeoutFlag int
	retriesFlag int
)

var rootCmd = &cobra.Command{
	Use:   "vd",
	Short: "Value Domain API CLI",
	Long: `バリュードメイン（Value Domain）の API を非対話で操作するCLIです。

ドメイン・DNS設定・ネームサーバー・自動更新・有効期限・移管・Whois・
無料ネームサーバー・コアサーバー・VALUE-IP・APIログを扱います。
プロンプトは一切出ないので、スクリプトやAIエージェントから呼び出せます。

出力は stdout に結果のみ、注意書きとエラーは stderr、失敗時は終了コード非0。
機械処理するときは --format json を付けてください。

このバイナリに埋め込まれた完全なリファレンス: vd llm`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Root returns the assembled command tree without executing it, so the catalog
// generator works from the same definition main dispatches on.
func Root() *cobra.Command { return rootCmd }

// Execute runs the CLI.
func Execute(version string) {
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&profileFlag, "profile", "", "使用するプロファイル名。明示すると環境変数のキーより優先される (env: VD_PROFILE)")
	pf.StringVar(&apiKeyFlag, "api-key", "", "APIキーを直接指定する。シェル履歴に残るため通常は環境変数 VALUE_DOMAIN_API_KEY を使うこと")
	pf.StringVar(&formatFlag, "format", "text", "出力形式: text（人間向け）| json（機械処理はこちら）")
	pf.BoolVar(&dryRun, "dry-run", false, "書き込み系: 送信する内容を表示するだけで、APIには何も送らない")
	pf.BoolVar(&revealFlag, "reveal", false, "移管コード（authcode）とダイナミックDNSのパスワードを伏せずに出力する")
	pf.IntVar(&timeoutFlag, "timeout", 60, "1リクエストのタイムアウト秒数")
	pf.IntVar(&retriesFlag, "retries", 3, "読み取りの 429・502・503・504 を再試行する回数（書き込みは429のみ）")
}
