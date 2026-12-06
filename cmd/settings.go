package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// The per-domain settings all follow one shape in the API:
//
//	GET /domains/<setting>            every domain
//	GET /domains/{domain}/<setting>   one domain
//	PUT /domains/{domain}/<setting>   change it
//
// settingGroup builds list + get for that shape; each caller adds its own
// write command because the bodies differ.
func settingGroup(use, short, apiName string, cols, first []string, long string, writes ...*cobra.Command) *cobra.Command {
	list := newList("list", short+"（全ドメイン）",
		fmt.Sprintf("全ドメインの%s です（GET /domains/%s）。--all で全件。", short, apiName),
		"/domains/"+apiName, cols, fmt.Sprintf("  vd %s list --all", use))
	get := newGet("get <domain>", short+"（1ドメイン）",
		fmt.Sprintf("1ドメインの%s です（GET /domains/{domain}/%s）。\n\n%s", short, apiName, domainArgHelp),
		"/domains/{domain}/"+apiName, 1, first, fmt.Sprintf("  vd %s get example.com", use))
	children := append([]*cobra.Command{list, get}, writes...)
	return group(use, short, long, children...)
}

func newExpirationCmd() *cobra.Command {
	var years int
	extend := &cobra.Command{
		Use:   "extend <domain>",
		Short: "有効期限を延長する（料金が発生する）",
		Long: `ドメインを更新して有効期限を延ばします（PUT /domains/{domain}/expiration）。
**料金が発生し、取り消せません。** --yes が要ります。

延長できる年数は 1〜9 で、ドメインの最大更新可能年数を超えるとエラーです。
通信が途中で切れても再送しません（二重に課金されるのを避けるため）。
そのときは vd logs list で実際に処理されたかを確かめてください。`,
		Example: `  vd expiration extend example.com --years 1 --dry-run
  vd expiration extend example.com --years 1 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if years < 1 || years > 9 {
				return fmt.Errorf("--years は 1〜9 です（指定値: %d）", years)
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/expiration", args[0]),
				Body: map[string]any{"years": years}, Gate: true, Charges: true,
				What:  fmt.Sprintf("%s の有効期限を %d 年延長", args[0], years),
				First: []string{"domainname", "expirationdate"}}.run(cmd)
		},
	}
	extend.Flags().IntVar(&years, "years", 1, "延長する年数（1〜9）")
	addYes(extend)
	return settingGroup("expiration", "有効期限", "expiration",
		[]string{"domainid", "domainname", "expirationdate"}, []string{"domainname", "expirationdate"},
		"ドメインの有効期限の確認と延長（更新）。", extend)
}

const autorenewHelp = `自動更新は「全体設定」と「ドメイン個別設定」の組み合わせで決まります。

  --all（autorenew_all。アカウント全体の設定）
     0  自動更新しないA（ドメイン個別設定を優先）
     9  自動更新しないB（ドメイン個別設定を無視）
    10  自動更新するA  （ドメイン個別設定を優先）
    11  自動更新するB  （ドメイン個別設定を無視）
  --domain（autorenew_domain。そのドメインだけの設定）
     0  全体設定に従う
     9  自動更新しない
    10  自動更新する

結果の autorenew（0/1）が、実際に自動更新されるかどうかです。
--all はアカウントの全ドメインに効くので、1ドメインだけ変えたいときは
--domain だけを渡してください。`

func newAutorenewCmd() *cobra.Command {
	var all, dom string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "自動更新の設定を変える",
		Long:  "自動更新の設定を変えます（PUT /domains/{domain}/autorenew）。\n\n" + autorenewHelp,
		Example: `  vd autorenew set example.com --domain on
  vd autorenew set example.com --domain off
  vd autorenew set example.com --domain 0      # 全体設定に従う`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if dom != "" {
				v, err := autorenewValue("domain", dom, map[string]int{"0": 0, "inherit": 0, "9": 9, "off": 9, "10": 10, "on": 10})
				if err != nil {
					return err
				}
				body["autorenew_domain"] = v
			}
			if all != "" {
				v, err := autorenewValue("all", all, map[string]int{"0": 0, "9": 9, "10": 10, "11": 11})
				if err != nil {
					return err
				}
				body["autorenew_all"] = v
			}
			if len(body) == 0 {
				return errors.New("--domain か --all のどちらかを指定してください")
			}
			what := args[0] + " の自動更新設定を変更"
			if _, ok := body["autorenew_all"]; ok {
				what += "（--all はアカウントの全ドメインに効く）"
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/autorenew", args[0]), Body: body,
				What: what, First: []string{"domainname", "autorenew", "autorenew_all", "autorenew_domain"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&dom, "domain", "", "ドメイン個別設定: on(10) | off(9) | inherit(0)")
	set.Flags().StringVar(&all, "all", "", "全体設定: 0 | 9 | 10 | 11（アカウントの全ドメインに効く）")
	return settingGroup("autorenew", "自動更新の設定", "autorenew",
		[]string{"domainid", "domainname", "autorenew", "autorenew_all", "autorenew_domain"},
		[]string{"domainname", "autorenew", "autorenew_all", "autorenew_domain"}, autorenewHelp, set)
}

func autorenewValue(flag, v string, allowed map[string]int) (int, error) {
	if n, ok := allowed[strings.ToLower(strings.TrimSpace(v))]; ok {
		return n, nil
	}
	keys := make([]string, 0, len(allowed))
	for k := range allowed {
		keys = append(keys, k)
	}
	return 0, fmt.Errorf("--%s に %q は使えません（使える値: %s）", flag, v, strings.Join(sortedStrings(keys), " / "))
}

func newTransferlockCmd() *cobra.Command {
	var lock string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "移管ロックを有効／無効にする",
		Long: `移管ロックを切り替えます（PUT /domains/{domain}/transferlock）。

off にすると、移管コード（authcode）を知っている人が他社へ移管できる状態に
なります。他社へ移す直前だけ off にし、終わったら on に戻してください。`,
		Example: `  vd transferlock set example.com --lock on`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := onOff("lock", lock)
			if err != nil {
				return err
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/transferlock", args[0]),
				Body: map[string]any{"transfer_lock": v}, What: fmt.Sprintf("%s の移管ロックを %s", args[0], lock),
				First: []string{"domainname", "transfer_lock"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&lock, "lock", "", "on | off")
	_ = set.MarkFlagRequired("lock")
	return settingGroup("transferlock", "移管ロック", "transferlock",
		[]string{"domainid", "domainname", "transfer_lock", "authcode"}, []string{"domainname", "transfer_lock", "authcode"},
		"移管ロックと移管コード（authcode）。authcode は --reveal を付けたときだけ表示します。", set)
}

func newWhoisCmd() *cobra.Command {
	var proxy, contact string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "Whois代行と連絡先を変える",
		Long: `Whois代行（whois_proxy）と登録者などの連絡先を変えます（PUT /domains/{domain}/whois）。

変えないものは渡さないでください。--whois-proxy を省くと代行設定は送らず、
--contact-file を省くと連絡先は送りません。連絡先の形は vd llm の「連絡先ファイル」。`,
		Example: `  vd whois set example.com --whois-proxy on
  vd whois set example.com --contact-file contact.json --dry-run`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if proxy != "" {
				v, err := onOff("whois-proxy", proxy)
				if err != nil {
					return err
				}
				body["whois_proxy"] = v
			}
			if contact != "" {
				c, err := contactBody(contact)
				if err != nil {
					return err
				}
				body["contact"] = c
			}
			if len(body) == 0 {
				return errors.New("--whois-proxy か --contact-file のどちらかを指定してください")
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/whois", args[0]), Body: body,
				What: args[0] + " の Whois 情報を変更", First: []string{"domainname", "whoisproxy"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&proxy, "whois-proxy", "", "Whois代行: on | off")
	set.Flags().StringVar(&contact, "contact-file", "", "連絡先のJSONファイル（- で標準入力）")
	return settingGroup("whois", "Whois情報", "whois",
		[]string{"domainid", "domainname", "whoisproxy"}, []string{"domainname", "whoisproxy"},
		"Whois代行の有無と連絡先（registrant / admin / tech / billing）。", set)
}

func newNameserversCmd() *cobra.Command {
	var ns []string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "ネームサーバーを差し替える",
		Long: `ドメインのネームサーバーを、渡したものに丸ごと差し替えます
（PUT /domains/{domain}/nameserver）。

これが変わると、そのドメインの名前解決の先が変わります。Value Domain の
DNS 設定（vd dns）が効くのは、ここが ns1〜5.value-domain.com（ns_type
valuedomain1）か ns11〜13.value-domain.com（valuedomain11）のときだけです。
--dry-run で現在の値との差を確認してから送ってください。--yes が要ります。`,
		Example: `  vd nameservers set example.com --ns ns1.value-domain.com --ns ns2.value-domain.com --ns ns3.value-domain.com --dry-run
  vd nameservers set example.com --ns ns1.value-domain.com --ns ns2.value-domain.com --ns ns3.value-domain.com --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var list []string
			for _, n := range ns {
				for _, p := range strings.Split(n, ",") {
					if p = strings.TrimSpace(p); p != "" {
						list = append(list, p)
					}
				}
			}
			if len(list) < 2 {
				return errors.New("--ns を2つ以上指定してください（ネームサーバーは通常2台以上）")
			}
			if dryRun {
				if cl, _, err := client(); err == nil {
					if resp, err := cl.Get(cmd.Context(), pathFor("/domains/{domain}/nameserver", args[0]), nil); err == nil {
						var cur struct {
							NS []string `json:"ns"`
						}
						if json.Unmarshal(resp.Results, &cur) == nil {
							fmt.Fprintf(os.Stderr, "現在: %s\n変更後: %s\n", strings.Join(cur.NS, ", "), strings.Join(list, ", "))
						}
					}
				}
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/nameserver", args[0]),
				Body: map[string]any{"ns": list}, Gate: true, What: args[0] + " のネームサーバーを " + strings.Join(list, ", ") + " に変更",
				First: []string{"domainname", "ns"}}.run(cmd)
		},
	}
	set.Flags().StringArrayVar(&ns, "ns", nil, "ネームサーバー（複数回指定、またはカンマ区切り）")
	addYes(set)
	return settingGroup("nameservers", "ネームサーバー", "nameserver",
		[]string{"domainid", "domainname", "ns"}, []string{"domainname", "ns"},
		"ドメインのネームサーバー（委任先）。DNSレコードは vd dns。", set)
}

func newDynamicDNSCmd() *cobra.Command {
	var enable string
	var pwStdin bool
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "ダイナミックDNSを有効／無効にする",
		Long: `ダイナミックDNSを切り替えます（PUT /domains/{domain}/dynamicdns）。
パスワードを変えるときは --password-stdin で標準入力から渡します（画面とシェル履歴に残さないため）。`,
		Example: `  vd dynamicdns set example.com --enable on
  pbpaste | vd dynamicdns set example.com --enable on --password-stdin`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if enable != "" {
				v, err := onOff("enable", enable)
				if err != nil {
					return err
				}
				body["dynamicdns"] = v
			}
			if pwStdin {
				pw, err := readText("", "-", "パスワード")
				if err != nil {
					return err
				}
				pw = strings.TrimSpace(pw)
				if pw == "" {
					return errors.New("標準入力からパスワードを読めませんでした")
				}
				body["password"] = pw
			}
			if len(body) == 0 {
				return errors.New("--enable か --password-stdin を指定してください")
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/dynamicdns", args[0]), Body: body,
				What: args[0] + " のダイナミックDNS設定を変更", First: []string{"domainname", "dynamicdns", "url"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&enable, "enable", "", "on | off")
	set.Flags().BoolVar(&pwStdin, "password-stdin", false, "新しいパスワードを標準入力から読む")
	return settingGroup("dynamicdns", "ダイナミックDNS", "dynamicdns",
		[]string{"domainid", "domainname", "dynamicdns", "url"}, []string{"domainname", "dynamicdns", "url", "password"},
		"ダイナミックDNSの有効／無効と更新用URL。password は --reveal を付けたときだけ表示します。", set)
}

func newDNSSECCmd() *cobra.Command {
	var dsFile string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "DSレコードを登録し直す",
		Long: `レジストリに登録する DS レコードを、渡したものに丸ごと差し替えます
（PUT /domains/{domain}/dnssec）。

--ds-file には次の形の JSON 配列を渡します（空配列 [] で DNSSEC を外す）:

  [{"keytag": 12345, "alg": 13, "digesttype": 2, "digest": "ABCDEF…"}]

DS を間違えると、検証するリゾルバからそのドメインが引けなくなります。
DNSKEY と一致していることを確かめてから送ってください。`,
		Example: `  vd dnssec set example.com --ds-file ds.json --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := readJSONFile(dsFile, "DSレコード")
			if err != nil {
				return err
			}
			var ds []map[string]any
			if err := json.Unmarshal(raw, &ds); err != nil {
				return fmt.Errorf("--ds-file は JSON 配列にしてください: %w", err)
			}
			for i, d := range ds {
				for _, k := range []string{"keytag", "alg", "digesttype", "digest"} {
					if _, ok := d[k]; !ok {
						return fmt.Errorf("DSレコード %d 件目に %s がありません", i+1, k)
					}
				}
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/dnssec", args[0]),
				Body: map[string]any{"ds_records": ds}, Gate: true,
				What:  fmt.Sprintf("%s の DS レコードを %d 件に差し替え", args[0], len(ds)),
				First: []string{"domainname", "ds_records"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&dsFile, "ds-file", "", "DSレコードのJSON配列ファイル（- で標準入力）")
	_ = set.MarkFlagRequired("ds-file")
	addYes(set)
	return settingGroup("dnssec", "DNSSEC（DSレコード）", "dnssec",
		[]string{"domainid", "domainname", "ds_records"}, []string{"domainname", "ds_records"},
		"レジストリに登録した DS レコード。", set)
}

func newOwnershipCmd() *cobra.Command {
	var user, msg string
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "ドメインを別の Value Domain ユーザーへ譲る",
		Long: `ドメインの所有権を別の Value Domain ユーザーへ移します
（PUT /domains/{domain}/localtransfer。ユーザー間移動）。

移したドメインは、このアカウントからは操作できなくなります。--yes が要ります。`,
		Example: `  vd ownership set example.com --username other-user --message "引き継ぎ分です" --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if user == "" {
				return errors.New("--username で譲り先のユーザー名を指定してください")
			}
			body := map[string]any{"username": user}
			if msg != "" {
				body["message"] = msg
			}
			return write{Method: "PUT", Path: pathFor("/domains/{domain}/localtransfer", args[0]), Body: body, Gate: true,
				What: fmt.Sprintf("%s をユーザー %s へ譲る", args[0], user), First: []string{"domainname", "username"}}.run(cmd)
		},
	}
	set.Flags().StringVar(&user, "username", "", "譲り先の Value Domain ユーザー名")
	set.Flags().StringVar(&msg, "message", "", "譲り先に表示するメッセージ")
	addYes(set)
	return settingGroup("ownership", "ドメインの所有者", "localtransfer",
		[]string{"domainid", "domainname", "username"}, []string{"domainname", "username"},
		"ドメインの所有ユーザー（API の localtransfer）。", set)
}

func sortedStrings(s []string) []string {
	out := append([]string(nil), s...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func init() {
	rootCmd.AddCommand(newExpirationCmd(), newAutorenewCmd(), newTransferlockCmd(), newWhoisCmd(),
		newNameserversCmd(), newDynamicDNSCmd(), newDNSSECCmd(), newOwnershipCmd())
}
