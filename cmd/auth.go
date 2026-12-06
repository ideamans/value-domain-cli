package cmd

import (
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/config"
	"github.com/ideamans/value-domain-cli/internal/output"
	"github.com/ideamans/value-domain-cli/internal/vdapi"
)

var authVerify bool

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "認証状態を確認する",
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "どの認証情報がどこから使われるかを表示する",
	Long: `解決された認証情報の「出どころ」を表示します。APIキーそのものは出力しません。

何も設定されていなくても動作し、不足しているものを示します（終了コード0）。
--verify を付けると GET /domains?limit=1 を1回だけ呼び、キーが通るかと
管理ドメインの件数を確認します。書き込む前に必ず実行してください。`,
	Example: `  vd auth status
  vd auth status --verify --format json`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		cfgPath, _ := config.FilePath()
		envKey, envName := config.KeyFromEnv()
		status := map[string]any{
			"config_path":      cfgPath,
			"env_var":          envName,
			"env_key_present":  envKey != "",
			"profiles":         cfg.ProfileNames(),
			"default_profile":  cfg.DefaultProfile,
			"explicit_profile": config.ExplicitProfile(profileFlag),
		}
		creds, resolveErr := config.Resolve(apiKeyFlag, profileFlag)
		if resolveErr != nil {
			status["configured"] = false
			status["problem"] = resolveErr.Error()
		} else {
			status["configured"] = true
			status["source"] = creds.Source
			status["api_base"] = creds.APIBase
		}
		if authVerify {
			if resolveErr != nil {
				status["verified"] = false
				status["verify_error"] = resolveErr.Error()
			} else {
				c := vdapi.New(creds)
				c.SetTimeout(timeoutSeconds())
				_, paging, err := c.List(cmd.Context(), "/domains", nil, vdapi.ListOptions{Limit: 1})
				if err != nil {
					status["verified"] = false
					status["verify_error"] = err.Error()
				} else {
					status["verified"] = true
					if paging != nil {
						status["domain_count"] = paging.Max
					}
				}
			}
		}
		err = emit(status, func(w io.Writer) {
			pairs := [][2]string{
				{"設定ファイル", cfgPath},
				{"環境変数", envName},
				{"既定プロファイル", cfg.DefaultProfile},
				{"明示指定されたプロファイル", config.ExplicitProfile(profileFlag)},
			}
			if resolveErr != nil {
				pairs = append(pairs, [2]string{"認証情報", "未設定"})
			} else {
				pairs = append(pairs, [2]string{"認証情報の出どころ", creds.Source}, [2]string{"APIベースURL", creds.APIBase})
			}
			if v, ok := status["verified"].(bool); ok {
				if v {
					pairs = append(pairs, [2]string{"疎通確認", "成功"},
						[2]string{"管理ドメイン数", fmt.Sprint(status["domain_count"])})
				} else {
					pairs = append(pairs, [2]string{"疎通確認", "失敗: " + fmt.Sprint(status["verify_error"])})
				}
			}
			output.KeyValue(w, pairs)
			if resolveErr != nil {
				fmt.Fprintln(w, "\n"+resolveErr.Error())
			}
		})
		if err != nil {
			return err
		}
		if v, ok := status["verified"].(bool); ok && !v {
			return fmt.Errorf("疎通確認に失敗しました: %v", status["verify_error"])
		}
		return nil
	},
}

func timeoutSeconds() time.Duration { return time.Duration(timeoutFlag) * time.Second }

func init() {
	authStatusCmd.Flags().BoolVar(&authVerify, "verify", false, "GET /domains を1回呼んで実際に通るか確認する")
	authCmd.AddCommand(authStatusCmd)
	rootCmd.AddCommand(authCmd)
}
