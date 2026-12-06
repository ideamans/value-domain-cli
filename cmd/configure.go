package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/config"
	"github.com/ideamans/value-domain-cli/internal/output"
)

var (
	configureName        string
	configureKeyStdin    bool
	configureDescription string
	configureAPIBase     string
	configureSetDefault  bool
)

var configureCmd = &cobra.Command{
	Use:   "configure",
	Short: "APIキーをプロファイルとして保存する",
	Long: `APIキーを ~/.config/value-domain/ に保存します。

キーは credentials.json（0600）に、それ以外の設定は config.toml に分けて
保存されます。キーは画面に出力されません。

APIキー（Bearer トークン）は Value Domain のコントロールパネルの API 設定で
発行します。コマンドラインに直接書くとシェル履歴に残るので --key-stdin を
推奨します。

保存しなくても、環境変数 VALUE_DOMAIN_API_KEY だけで全コマンドが動きます。
CI やエージェントからはそちらを使ってください。

プロファイルを作っても、--profile を付けない限り環境変数のキーが使われます。
使い分けるときは --profile <名前> か VD_PROFILE=<名前> を明示してください。`,
	Example: `  # 環境変数のキーを既定プロファイルとして保存
  vd configure

  # 標準入力からキーを渡す（シェル履歴に残らない）
  pbpaste | vd configure --name client-a --key-stdin

  # 複数アカウントを使い分ける
  op read "op://<vault>/<item>/credential" | vd configure --name ideamans --key-stdin --description "自社アカウント"
  vd profiles use ideamans`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		name := configureName
		if name == "" {
			name = "default"
		}
		key, err := resolveConfigureKey()
		if err != nil {
			return err
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		profile := cfg.Profiles[name]
		if configureDescription != "" {
			profile.Description = configureDescription
		}
		if configureAPIBase != "" {
			profile.APIBase = configureAPIBase
		}
		cfg.Profiles[name] = profile
		if configureSetDefault || cfg.DefaultProfile == "" {
			cfg.DefaultProfile = name
		}
		if err := cfg.Save(); err != nil {
			return err
		}
		if err := config.SetKey(name, key); err != nil {
			return err
		}
		cfgPath, _ := config.FilePath()
		credPath, _ := config.CredentialsPath()
		return emit(map[string]any{
			"profile":          name,
			"default_profile":  cfg.DefaultProfile,
			"config_path":      cfgPath,
			"credentials_path": credPath,
		}, func(w io.Writer) {
			output.KeyValue(w, [][2]string{
				{"プロファイル", name},
				{"既定プロファイル", cfg.DefaultProfile},
				{"設定ファイル", cfgPath},
				{"キー保存先", credPath},
			})
			fmt.Fprintln(w, "\n疎通確認: vd auth status --verify")
		})
	},
}

// resolveConfigureKey takes the key from stdin, then --api-key, then the
// environment. It never prints the value.
func resolveConfigureKey() (string, error) {
	if configureKeyStdin {
		data, err := io.ReadAll(bufio.NewReader(os.Stdin))
		if err != nil {
			return "", err
		}
		key := strings.TrimSpace(string(data))
		if key == "" {
			return "", errors.New("標準入力からAPIキーを読めませんでした")
		}
		return key, nil
	}
	if apiKeyFlag != "" {
		return apiKeyFlag, nil
	}
	if key, name := config.KeyFromEnv(); key != "" {
		output.Notice("環境変数 %s のキーを保存します", name)
		return key, nil
	}
	return "", errors.New(`APIキーがありません。次のいずれかで渡してください:
  - pbpaste | vd configure --key-stdin
  - vd configure --api-key <APIキー>   （シェル履歴に残ります）
  - 環境変数 VALUE_DOMAIN_API_KEY を設定してから vd configure`)
}

var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "保存済みプロファイルを操作する",
}

var profilesListCmd = &cobra.Command{
	Use:   "list",
	Short: "プロファイルの一覧を表示する",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		type row struct {
			Name        string `json:"name"`
			Default     bool   `json:"default"`
			HasKey      bool   `json:"has_key"`
			Description string `json:"description,omitempty"`
			APIBase     string `json:"api_base,omitempty"`
		}
		rows := []row{}
		for _, name := range cfg.ProfileNames() {
			p := cfg.Profiles[name]
			rows = append(rows, row{Name: name, Default: name == cfg.DefaultProfile, HasKey: config.HasKey(name),
				Description: p.Description, APIBase: p.APIBase})
		}
		err = emit(rows, func(w io.Writer) {
			if len(rows) == 0 {
				fmt.Fprintln(w, "プロファイルはありません（vd configure で作成、または VALUE_DOMAIN_API_KEY を使用）")
				return
			}
			table := make([][]string, 0, len(rows))
			for _, r := range rows {
				mark := ""
				if r.Default {
					mark = "*"
				}
				key := "なし"
				if r.HasKey {
					key = "あり"
				}
				table = append(table, []string{mark, r.Name, key, r.Description})
			}
			output.Table(w, []string{"", "プロファイル", "APIキー", "説明"}, table)
		})
		if err != nil {
			return err
		}
		warnEnvShadowsProfiles(cfg)
		return nil
	},
}

// warnEnvShadowsProfiles points out that an ambient key is what will actually
// be used. Without an explicit --profile the environment wins, so a user who
// just ran `profiles use client-a` would otherwise change the wrong account.
func warnEnvShadowsProfiles(cfg *config.Config) {
	if len(cfg.Profiles) == 0 || config.ExplicitProfile(profileFlag) != "" {
		return
	}
	if _, envName := config.KeyFromEnv(); envName != "" {
		output.Notice("注意: 環境変数 %s が設定されているため、既定ではそちらが使われます。", envName)
		output.Notice("      プロファイルを使うには --profile <名前> か VD_PROFILE=<名前> を指定してください。")
	}
}

var profilesUseCmd = &cobra.Command{
	Use:   "use <profile>",
	Short: "既定プロファイルを切り替える",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if _, ok := cfg.Profiles[args[0]]; !ok {
			return fmt.Errorf("プロファイル %q がありません（vd profiles list）", args[0])
		}
		cfg.DefaultProfile = args[0]
		if err := cfg.Save(); err != nil {
			return err
		}
		if err := emit(map[string]string{"default_profile": args[0]}, func(w io.Writer) {
			fmt.Fprintf(w, "既定プロファイルを %s にしました\n", args[0])
		}); err != nil {
			return err
		}
		warnEnvShadowsProfiles(cfg)
		return nil
	},
}

var profilesRemoveCmd = &cobra.Command{
	Use:   "remove <profile>",
	Short: "プロファイルとそのAPIキーを手元から削除する（Value Domain 側のキーは失効しない）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if _, ok := cfg.Profiles[args[0]]; !ok {
			return fmt.Errorf("プロファイル %q がありません（vd profiles list）", args[0])
		}
		delete(cfg.Profiles, args[0])
		if cfg.DefaultProfile == args[0] {
			cfg.DefaultProfile = ""
		}
		if err := cfg.Save(); err != nil {
			return err
		}
		if err := config.RemoveKey(args[0]); err != nil {
			return err
		}
		return emit(map[string]string{"removed": args[0]}, func(w io.Writer) {
			fmt.Fprintf(w, "プロファイル %s を削除しました\n", args[0])
		})
	},
}

func init() {
	configureCmd.Flags().StringVar(&configureName, "name", "", "プロファイル名（既定: default）")
	configureCmd.Flags().BoolVar(&configureKeyStdin, "key-stdin", false, "APIキーを標準入力から読む")
	configureCmd.Flags().StringVar(&configureDescription, "description", "", "どのアカウントかを示すメモ")
	configureCmd.Flags().StringVar(&configureAPIBase, "api-base", "", "APIのベースURLを上書きする")
	configureCmd.Flags().BoolVar(&configureSetDefault, "default", false, "このプロファイルを既定にする")

	profilesCmd.AddCommand(profilesListCmd, profilesUseCmd, profilesRemoveCmd)
	rootCmd.AddCommand(configureCmd, profilesCmd)
}
