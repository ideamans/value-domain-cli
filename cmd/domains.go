package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/output"
)

var domainCols = []string{"domainid", "domainname", "registrar", "expirationdate", "autorenew"}

const domainArgHelp = `<domain> はドメイン名（example.com）でもドメインID（vd domains list の domainid）でも構いません。`

// splitDomain separates "example.co.jp" into sld "example" and tld "co.jp".
func splitDomain(name string) (sld, tld string, err error) {
	name = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".")
	i := strings.Index(name, ".")
	if i <= 0 || i == len(name)-1 {
		return "", "", fmt.Errorf("ドメイン名 %q を sld と tld に分けられません（例: example.com）", name)
	}
	return name[:i], name[i+1:], nil
}

// contactBody reads a contact file. It accepts either the full
// {"registrant":…, "admin":…, "tech":…, "billing":…} object or a single
// contact, which is then used for all four roles.
func contactBody(file string) (map[string]any, error) {
	raw, err := readJSONFile(file, "連絡先")
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("%s は JSON オブジェクトにしてください: %w", file, err)
	}
	roles := []string{"registrant", "admin", "tech", "billing"}
	hasRole := false
	for _, r := range roles {
		if _, ok := m[r]; ok {
			hasRole = true
		}
	}
	if hasRole {
		for _, r := range roles {
			if _, ok := m[r]; !ok {
				return nil, fmt.Errorf("%s に %s がありません（4つの役割をすべて書くか、1人分だけを書いて全役割に使ってください）", file, r)
			}
		}
		return m, nil
	}
	if _, ok := m["email"]; !ok {
		return nil, fmt.Errorf("%s に email がありません。連絡先の形は vd llm の「連絡先ファイル」を見てください", file)
	}
	out := map[string]any{}
	for _, r := range roles {
		out[r] = m
	}
	return out, nil
}

func newDomainsCmd() *cobra.Command {
	list := newList("list", "管理しているドメインの一覧", `アカウントで管理しているドメインの一覧です（GET /domains）。

既定ではAPIの既定件数だけ返ります。全件が要るときは --all を付けてください。
json の paging.max は「総件数」です（ページ数ではありません）。`,
		"/domains", domainCols, `  vd domains list --all
  vd domains list --all --format json | jq -r '.results[].domainname'`)

	get := newGet("get <domain>", "ドメインの詳細（状態・ネームサーバー・Whois連絡先）",
		"ドメインの詳細です（GET /domains/{domain}）。\n\n"+domainArgHelp+"\n\n有効期限切れのドメインは HTTP 500「Error 1 has occurred.」になります。",
		"/domains/{domain}", 1, []string{"domainid", "domainname", "registrar", "expirationdate", "status", "ns"},
		"  vd domains get example.com")

	var (
		regYears   int
		regNS      []string
		regProxy   string
		regContact string
	)
	register := &cobra.Command{
		Use:   "register <domain>",
		Short: "ドメインを新規登録する（料金が発生する）",
		Long: `ドメインを新規に取得します（POST /domains）。**料金が発生し、取り消せません。**
--yes が無いと実行しません。まず --dry-run で送信内容を確かめてください。

空きは事前に vd domains search で確かめます。レジストラは GMO だけです。
連絡先は --contact-file に JSON で渡します（形は vd llm の「連絡先ファイル」）。`,
		Example: `  vd domains search my-new-site.com
  vd domains register my-new-site.com --years 1 --ns ns1.value-domain.com --ns ns2.value-domain.com \
    --whois-proxy on --contact-file contact.json --dry-run
  vd domains register my-new-site.com ... --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sld, tld, err := splitDomain(args[0])
			if err != nil {
				return err
			}
			if len(regNS) == 0 {
				return errors.New("--ns でネームサーバーを1つ以上指定してください（例: --ns ns1.value-domain.com --ns ns2.value-domain.com）")
			}
			if regContact == "" {
				return errors.New("--contact-file で連絡先（JSON）を指定してください")
			}
			contact, err := contactBody(regContact)
			if err != nil {
				return err
			}
			if regYears < 1 || regYears > 10 {
				return fmt.Errorf("--years は 1〜10 です（指定値: %d）", regYears)
			}
			proxy, err := onOff("whois-proxy", regProxy)
			if err != nil {
				return err
			}
			body := map[string]any{"registrar": "GMO", "sld": sld, "tld": tld, "years": regYears,
				"ns": regNS, "whois_proxy": proxy, "contact": contact}
			return write{Method: "POST", Path: "/domains", Body: body, Gate: true, Charges: true,
				What: fmt.Sprintf("%s.%s を %d 年で新規登録", sld, tld, regYears)}.run(cmd)
		},
	}
	register.Flags().IntVar(&regYears, "years", 1, "登録年数（1〜10）")
	register.Flags().StringArrayVar(&regNS, "ns", nil, "ネームサーバー（複数回指定）")
	register.Flags().StringVar(&regProxy, "whois-proxy", "on", "Whois代行: on | off")
	register.Flags().StringVar(&regContact, "contact-file", "", "連絡先のJSONファイル（- で標準入力）")
	addYes(register)

	del := &cobra.Command{
		Use:   "delete <domain>",
		Short: "ドメインをアカウントの管理から外す",
		Long: `ドメインをアカウントの管理から外します（DELETE /domains/{domain}）。
ドメインそのものは有効期限まで失効しませんが、この CLI からもコントロール
パネルからも触れなくなります。--yes が要ります。

` + domainArgHelp,
		Example: `  vd domains delete old-site.com --dry-run
  vd domains delete old-site.com --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return write{Method: "DELETE", Path: pathFor("/domains/{domain}", args[0]), Gate: true,
				What: args[0] + " をアカウントの管理から外す"}.run(cmd)
		},
	}
	addYes(del)

	search := &cobra.Command{
		Use:   "search <domain>...",
		Short: "ドメインの空き状況を調べる",
		Long: `ドメインが取得できるかを調べます（GET /domainsearch）。複数まとめて渡せます。

status が "210 Domain name available" なら空き、"211 Domain name not available"
なら取得済みです。json には available（true/false）を足してあります。
日本語ドメインは Punycode（xn--…）で渡してください。`,
		Example: `  vd domains search my-new-site.com my-new-site.jp
  vd domains search my-new-site.com --format json | jq '.results[] | select(.available)'`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cl, _, err := client()
			if err != nil {
				return err
			}
			var names []string
			for _, a := range args {
				for _, p := range strings.Split(a, ",") {
					if p = strings.TrimSpace(p); p != "" {
						names = append(names, p)
					}
				}
			}
			resp, err := cl.Get(cmd.Context(), "/domainsearch", url.Values{"domainnames": {strings.Join(names, ",")}})
			if err != nil {
				return err
			}
			v, err := decode(resp.Results)
			if err != nil {
				return err
			}
			items, _ := v.([]any)
			for _, it := range items {
				if m, ok := it.(map[string]any); ok {
					st, _ := m["status"].(string)
					m["available"] = strings.HasPrefix(st, "210")
				}
			}
			return emit(map[string]any{"results": items}, func(w io.Writer) {
				rows := [][]string{}
				for _, it := range items {
					m, _ := it.(map[string]any)
					avail := "取得済み"
					if m["available"] == true {
						avail = "空き"
					}
					rows = append(rows, []string{cell(m["domainname"]), avail, cell(m["status"])})
				}
				output.Table(w, []string{"domainname", "空き", "status"}, rows)
			})
		},
	}

	return group("domains", "ドメインの一覧・詳細・新規登録・空き検索", "", list, get, register, del, search)
}

func init() { rootCmd.AddCommand(newDomainsCmd()) }
