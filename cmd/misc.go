package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// --- transfers (inbound transfer requests) ---------------------------------

func newTransfersCmd() *cobra.Command {
	cols := []string{"domainname", "transferorderid", "status", "expirationdate", "failurereason"}
	var domain string
	var o listOpts
	list := &cobra.Command{
		Use:   "list",
		Short: "移管申請の一覧",
		Long: `他社から Value Domain への移管申請の一覧です。
--domain を付けるとそのドメインの申請だけ（GET /domains/{domain}/transfer）、
付けなければアカウント全体（GET /domains/transfer）。

status: STAY（処理中）/ SUCCESS / CANCELED / FAILED。失敗理由は failurereason。`,
		Example: `  vd transfers list
  vd transfers list --domain example.com`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := o.validate(); err != nil {
				return err
			}
			cl, _, err := client()
			if err != nil {
				return err
			}
			path := "/domains/transfer"
			if domain != "" {
				path = pathFor("/domains/{domain}/transfer", domain)
			}
			items, paging, err := cl.List(cmd.Context(), path, nil, o.ListOptions)
			if err != nil {
				return err
			}
			return emitList(items, paging, cols)
		},
	}
	list.Flags().StringVar(&domain, "domain", "", "このドメインの申請だけを出す")
	o.register(list)

	get := newGet("get <domain> <transferorderid>", "移管申請を1件表示", "GET /domains/{domain}/transfer/{transferorderid}",
		"/domains/{domain}/transfer/{transferorderid}", 2, []string{"domainname", "transferorderid", "status"},
		"  vd transfers get example.com GMO-XXXXXXXX")

	var authcode, proxy, contact string
	var ns []string
	var authStdin bool
	create := &cobra.Command{
		Use:   "create <domain>",
		Short: "他社から Value Domain への移管を申請する（料金が発生する）",
		Long: `他社で管理しているドメインを Value Domain へ移管する申請です
（POST /domains/{domain}/transfer）。**移管料金が発生します。** --yes が要ります。

移管コード（authcode）は移管元のレジストラで取得し、--authcode-stdin で
標準入力から渡してください（シェル履歴に残さないため）。移管元で移管ロックを
外しておく必要があります。`,
		Example: `  pbpaste | vd transfers create example.com --authcode-stdin --ns ns1.value-domain.com --ns ns2.value-domain.com --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			code := authcode
			if authStdin {
				t, err := readText("", "-", "移管コード")
				if err != nil {
					return err
				}
				code = strings.TrimSpace(t)
			}
			if code == "" {
				return errors.New("移管コードを --authcode-stdin（推奨）か --authcode で渡してください")
			}
			body := map[string]any{"registrar": "GMO", "authcode": code}
			if len(ns) > 0 {
				body["ns"] = ns
			}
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
			return write{Method: "POST", Path: pathFor("/domains/{domain}/transfer", args[0]), Body: body,
				Gate: true, Charges: true, What: args[0] + " の Value Domain への移管を申請",
				First: []string{"domainname", "transferorderid"}}.run(cmd)
		},
	}
	create.Flags().StringVar(&authcode, "authcode", "", "移管コード（シェル履歴に残るので --authcode-stdin を推奨）")
	create.Flags().BoolVar(&authStdin, "authcode-stdin", false, "移管コードを標準入力から読む")
	create.Flags().StringArrayVar(&ns, "ns", nil, "移管後のネームサーバー（複数回指定）")
	create.Flags().StringVar(&proxy, "whois-proxy", "", "Whois代行: on | off")
	create.Flags().StringVar(&contact, "contact-file", "", "連絡先のJSONファイル（- で標準入力）")
	addYes(create)

	del := &cobra.Command{
		Use:     "delete <domain> <transferorderid>",
		Short:   "移管申請を取り下げる",
		Long:    "移管申請を取り下げます（DELETE /domains/{domain}/transfer/{transferorderid}）。--yes が要ります。",
		Example: `  vd transfers delete example.com GMO-XXXXXXXX --yes`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return write{Method: "DELETE", Path: pathFor("/domains/{domain}/transfer/{transferorderid}", args...), Gate: true,
				What: fmt.Sprintf("%s の移管申請 %s を取り下げ", args[0], args[1])}.run(cmd)
		},
	}
	addYes(del)
	return group("transfers", "他社から Value Domain への移管申請", "", list, get, create, del)
}

// --- private nameservers (glue records) ------------------------------------

func newPrivateNSCmd() *cobra.Command {
	cols := []string{"hostname", "ipv4", "ipv6"}
	var o listOpts
	list := &cobra.Command{
		Use:     "list <domain>",
		Short:   "ドメインに登録したプライベートネームサーバーの一覧",
		Long:    "GET /domains/{domain}/privatenameserver。ns1.example.com のようにドメイン配下に置くネームサーバー（グルーレコード）です。",
		Example: `  vd privatens list example.com`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := o.validate(); err != nil {
				return err
			}
			cl, _, err := client()
			if err != nil {
				return err
			}
			items, paging, err := cl.List(cmd.Context(), pathFor("/domains/{domain}/privatenameserver", args[0]), nil, o.ListOptions)
			if err != nil {
				return err
			}
			// With none registered the API still returns one entry whose
			// hostname is empty. Drop it so "none" reads as none.
			kept := items[:0]
			for _, it := range items {
				var h struct {
					Hostname string `json:"hostname"`
				}
				if json.Unmarshal(it, &h) == nil && strings.TrimSpace(h.Hostname) == "" {
					continue
				}
				kept = append(kept, it)
			}
			return emitList(kept, paging, cols)
		},
	}
	o.register(list)
	get := newGet("get <domain> <hostname>", "プライベートネームサーバーを1件表示",
		"GET /domains/{domain}/privatenameserver/{hostname}", "/domains/{domain}/privatenameserver/{hostname}", 2,
		[]string{"hostname", "ipv4", "ipv6"}, "  vd privatens get example.com ns1.example.com")

	var v4, v6 string
	create := &cobra.Command{
		Use:     "create <domain> <hostname>",
		Short:   "プライベートネームサーバーを登録する",
		Long:    "POST /domains/{domain}/privatenameserver。IPアドレスは --ipv4 か --ipv6 のどちらか一方だけです。",
		Example: `  vd privatens create example.com ns1.example.com --ipv4 192.0.2.53`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (v4 == "") == (v6 == "") {
				return errors.New("--ipv4 か --ipv6 のどちらか一方だけを指定してください")
			}
			body := map[string]any{"hostname": args[1]}
			if v4 != "" {
				body["ipv4"] = v4
			} else {
				body["ipv6"] = v6
			}
			return write{Method: "POST", Path: pathFor("/domains/{domain}/privatenameserver", args[0]), Body: body,
				What: fmt.Sprintf("%s にプライベートネームサーバー %s を登録", args[0], args[1])}.run(cmd)
		},
	}
	create.Flags().StringVar(&v4, "ipv4", "", "IPv4アドレス")
	create.Flags().StringVar(&v6, "ipv6", "", "IPv6アドレス")

	del := &cobra.Command{
		Use:     "delete <domain> <hostname>",
		Short:   "プライベートネームサーバーを削除する",
		Long:    "DELETE /domains/{domain}/privatenameserver/{hostname}。どこかのドメインがこのホストに委任していると、そのドメインが引けなくなります。--yes が要ります。",
		Example: `  vd privatens delete example.com ns1.example.com --yes`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return write{Method: "DELETE", Path: pathFor("/domains/{domain}/privatenameserver/{hostname}", args...), Gate: true,
				What: fmt.Sprintf("%s のプライベートネームサーバー %s を削除", args[0], args[1])}.run(cmd)
		},
	}
	addYes(del)
	return group("privatens", "プライベートネームサーバー（ドメイン配下のネームサーバー）", "", list, get, create, del)
}

// --- API logs ---------------------------------------------------------------

func newLogsCmd() *cobra.Command {
	list := newList("list", "APIリクエストの履歴", `このアカウントで送った API リクエストの履歴です（GET /logs）。

書き込みの通信が途中で切れたとき、実際に処理されたかをここで確かめます
（この CLI は二重課金を避けるため書き込みを再送しません）。json には
リクエストとレスポンスの中身も入ります。`,
		"/logs", []string{"request_id", "datetime", "method", "path", "addr"},
		"  vd logs list --limit 20\n  vd logs list --order desc --limit 5 --format json")
	get := newGet("get <request_id>", "APIリクエストを1件表示", "GET /logs/{request_id}。request_id は各コマンドが stderr に出すもの、または vd logs list のもの。",
		"/logs/{request_id}", 1, []string{"request_id", "datetime", "method", "path"}, "  vd logs get 2026120612345678901234567V")
	return group("logs", "APIリクエストの履歴", "", list, get)
}

// --- core servers -----------------------------------------------------------

func newServersCmd() *cobra.Command {
	cols := []string{"webid", "webname", "expirationdate", "autorenew"}
	list := newList("list", "サーバー（コアサーバー）の一覧", "GET /coreservers", "/coreservers", cols, "  vd servers list")
	get := newGet("get <webid>", "サーバーの詳細", "GET /coreservers/{webid}。<webid> はサーバーID でも webname（example@b11.coreserver.jp）でも構いません。",
		"/coreservers/{webid}", 1, []string{"webid", "webname", "expirationdate"}, "  vd servers get 123456")

	var webDomain, www, wp string
	create := &cobra.Command{
		Use:   "create <webname>",
		Short: "サーバーを新しく作る（料金が発生する）",
		Long: `サーバーアカウントを構築します（POST /coreservers）。**料金が発生します。** --yes が要ります。
<webname> は「アカウント名@サーバー」（例: example@b11.coreserver.jp）。`,
		Example: `  vd servers create example@b11.coreserver.jp --domain example.com --www on --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{"webname": args[0]}
			if webDomain != "" {
				body["domainname"] = webDomain
			}
			for name, v := range map[string]string{"www_flg": www, "wp_flg": wp} {
				if v == "" {
					continue
				}
				n, err := onOff(strings.TrimSuffix(name, "_flg"), v)
				if err != nil {
					return err
				}
				body[name] = n
			}
			return write{Method: "POST", Path: "/coreservers", Body: body, Gate: true, Charges: true,
				What: "サーバー " + args[0] + " を構築"}.run(cmd)
		},
	}
	create.Flags().StringVar(&webDomain, "domain", "", "初期設定するドメイン名")
	create.Flags().StringVar(&www, "www", "", "ドメインに www を付けるか: on | off")
	create.Flags().StringVar(&wp, "wordpress", "", "WordPress を初期インストールするか: on | off")
	addYes(create)

	var months int
	extend := &cobra.Command{
		Use:     "extend <webid>",
		Short:   "サーバーの有効期限を延長する（料金が発生する）",
		Long:    "PUT /coreservers/{webid}/expiration。**料金が発生します。** --yes が要ります。通信が切れても再送しません（vd logs list で確認）。",
		Example: `  vd servers expiration extend 123456 --months 12 --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if months < 1 {
				return errors.New("--months は1以上です")
			}
			return write{Method: "PUT", Path: pathFor("/coreservers/{webid}/expiration", args[0]),
				Body: map[string]any{"months": months}, Gate: true, Charges: true,
				What: fmt.Sprintf("サーバー %s を %d か月延長", args[0], months)}.run(cmd)
		},
	}
	extend.Flags().IntVar(&months, "months", 1, "延長する月数")
	addYes(extend)
	expiration := group("expiration", "サーバーの有効期限", "",
		newList("list", "全サーバーの有効期限", "GET /coreservers/expiration", "/coreservers/expiration",
			[]string{"webid", "webname", "expirationdate"}, "  vd servers expiration list"),
		newGet("get <webid>", "サーバーの有効期限", "GET /coreservers/{webid}/expiration", "/coreservers/{webid}/expiration", 1,
			[]string{"webname", "expirationdate"}, "  vd servers expiration get 123456"),
		extend)

	var arAll, arServer string
	arSet := &cobra.Command{
		Use:   "set <webid>",
		Short: "サーバーの自動更新の設定を変える",
		Long: "PUT /coreservers/{webid}/autorenew。値の意味はドメインと同じです（vd autorenew --help）。" +
			"--server は on(10) / off(9) / inherit(0)、--all は 0 / 9 / 10 / 11。",
		Example: `  vd servers autorenew set 123456 --server on`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if arServer != "" {
				v, err := autorenewValue("server", arServer, map[string]int{"0": 0, "inherit": 0, "9": 9, "off": 9, "10": 10, "on": 10})
				if err != nil {
					return err
				}
				body["autorenew_server"] = v
			}
			if arAll != "" {
				v, err := autorenewValue("all", arAll, map[string]int{"0": 0, "9": 9, "10": 10, "11": 11})
				if err != nil {
					return err
				}
				body["autorenew_all"] = v
			}
			if len(body) == 0 {
				return errors.New("--server か --all のどちらかを指定してください")
			}
			return write{Method: "PUT", Path: pathFor("/coreservers/{webid}/autorenew", args[0]), Body: body,
				What: "サーバー " + args[0] + " の自動更新設定を変更"}.run(cmd)
		},
	}
	arSet.Flags().StringVar(&arServer, "server", "", "サーバー個別設定: on | off | inherit")
	arSet.Flags().StringVar(&arAll, "all", "", "全体設定: 0 | 9 | 10 | 11（全サーバーに効く）")
	autorenew := group("autorenew", "サーバーの自動更新", "",
		newList("list", "全サーバーの自動更新設定", "GET /coreservers/autorenew", "/coreservers/autorenew",
			[]string{"webid", "webname", "autorenew", "autorenew_all", "autorenew_server"}, "  vd servers autorenew list"),
		newGet("get <webid>", "サーバーの自動更新設定", "GET /coreservers/{webid}/autorenew", "/coreservers/{webid}/autorenew", 1,
			[]string{"webname", "autorenew", "autorenew_all", "autorenew_server"}, "  vd servers autorenew get 123456"),
		arSet)

	var resType string
	var resNum int
	resSet := &cobra.Command{
		Use:   "set <webid>",
		Short: "サーバーのリソース割当を変える（料金が発生しうる）",
		Long: `PUT /coreservers/{webid}/resource。--type はリソース名（disk_quota・db_num・ftp_num など。
vd servers resource get の項目名）、--num は割当数です。増やすと料金が発生しうるため --yes が要ります。`,
		Example: `  vd servers resource set 123456 --type disk_quota --num 200 --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if resType == "" {
				return errors.New("--type でリソース名を指定してください（vd servers resource get で一覧）")
			}
			return write{Method: "PUT", Path: pathFor("/coreservers/{webid}/resource", args[0]),
				Body: map[string]any{"type": resType, "num": resNum}, Gate: true, Charges: true,
				What: fmt.Sprintf("サーバー %s の %s を %d に変更", args[0], resType, resNum)}.run(cmd)
		},
	}
	resSet.Flags().StringVar(&resType, "type", "", "リソース名（disk_quota など）")
	resSet.Flags().IntVar(&resNum, "num", 0, "割当数")
	addYes(resSet)
	resource := group("resource", "サーバーのリソース割当", "",
		newGet("get <webid>", "サーバーのリソース割当", "GET /coreservers/{webid}/resource", "/coreservers/{webid}/resource", 1,
			[]string{"webname"}, "  vd servers resource get 123456"),
		resSet)

	return group("servers", "コアサーバー（Value Domain のレンタルサーバー）", "", list, get, create, expiration, autorenew, resource)
}

// --- VALUE-IP ----------------------------------------------------------------

func newValueIPsCmd() *cobra.Command {
	cols := []string{"vipid", "vipname", "webname", "domainname", "region", "expirationdate"}
	list := newList("list", "VALUE-IP の一覧", "GET /valueips", "/valueips", cols, "  vd valueips list")
	get := newGet("get <vipid>", "VALUE-IP の詳細", "GET /valueips/{vipid}", "/valueips/{vipid}", 1,
		[]string{"vipid", "vipname", "domainname"}, "  vd valueips get 1234")

	var servers []string
	var region string
	create := &cobra.Command{
		Use:     "create",
		Short:   "VALUE-IP を申し込む（料金が発生する）",
		Long:    "POST /valueips。--server にサーバー（webid か webname）、--region に JP か WR。**料金が発生します。** --yes が要ります。",
		Example: `  vd valueips create --server example@b11.coreserver.jp --region JP --dry-run`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(servers) == 0 {
				return errors.New("--server を1つ以上指定してください")
			}
			r := strings.ToUpper(region)
			if r != "JP" && r != "WR" {
				return fmt.Errorf("--region は JP か WR です（指定値: %q）", region)
			}
			var s any = servers
			if len(servers) == 1 {
				s = servers[0]
			}
			return write{Method: "POST", Path: "/valueips", Body: map[string]any{"servers": s, "region": r},
				Gate: true, Charges: true, What: "VALUE-IP を申し込み（" + strings.Join(servers, ", ") + "）"}.run(cmd)
		},
	}
	create.Flags().StringArrayVar(&servers, "server", nil, "対象サーバー（複数回指定）")
	create.Flags().StringVar(&region, "region", "JP", "JP | WR")
	addYes(create)

	var months int
	extend := &cobra.Command{
		Use:     "extend <vipid>",
		Short:   "VALUE-IP の有効期限を延長する（料金が発生する）",
		Long:    "PUT /valueips/{vipid}/expiration。**料金が発生します。** --yes が要ります。",
		Example: `  vd valueips expiration extend 1234 --months 12 --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if months < 1 {
				return errors.New("--months は1以上です")
			}
			return write{Method: "PUT", Path: pathFor("/valueips/{vipid}/expiration", args[0]),
				Body: map[string]any{"months": months}, Gate: true, Charges: true,
				What: fmt.Sprintf("VALUE-IP %s を %d か月延長", args[0], months)}.run(cmd)
		},
	}
	extend.Flags().IntVar(&months, "months", 1, "延長する月数")
	addYes(extend)
	expiration := group("expiration", "VALUE-IP の有効期限", "",
		newList("list", "全 VALUE-IP の有効期限", "GET /valueips/expiration", "/valueips/expiration",
			[]string{"vipid", "vipname", "expirationdate"}, "  vd valueips expiration list"),
		newGet("get <vipid>", "VALUE-IP の有効期限", "GET /valueips/{vipid}/expiration", "/valueips/{vipid}/expiration", 1,
			[]string{"vipname", "expirationdate"}, "  vd valueips expiration get 1234"),
		extend)

	var webid, vdomain, ssl, certid string
	setting := &cobra.Command{
		Use:     "set <vipid>",
		Short:   "VALUE-IP の割り当て（サーバー・ドメイン・SSL）を変える",
		Long:    "PUT /valueips/{vipid}/setting。--webid と --domain は必須です。",
		Example: `  vd valueips set 1234 --webid 123456 --domain example.com --ssl on --certid 9999`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if webid == "" || vdomain == "" {
				return errors.New("--webid と --domain を指定してください")
			}
			body := map[string]any{"webid": webid, "domainname": vdomain}
			if ssl != "" {
				v, err := onOff("ssl", ssl)
				if err != nil {
					return err
				}
				body["ssl_on"] = v
			}
			if certid != "" {
				body["certid"] = certid
			}
			return write{Method: "PUT", Path: pathFor("/valueips/{vipid}/setting", args[0]), Body: body,
				What: fmt.Sprintf("VALUE-IP %s を %s（%s）に割り当て", args[0], vdomain, webid)}.run(cmd)
		},
	}
	setting.Flags().StringVar(&webid, "webid", "", "サーバー（webid か webname）")
	setting.Flags().StringVar(&vdomain, "domain", "", "ドメイン名")
	setting.Flags().StringVar(&ssl, "ssl", "", "SSL: on | off")
	setting.Flags().StringVar(&certid, "certid", "", "証明書ID")

	purge := &cobra.Command{
		Use:     "purge-cache <vipid>",
		Short:   "VALUE-IP のキャッシュを消す",
		Long:    "DELETE /valueips/{vipid}/cache。",
		Example: `  vd valueips purge-cache 1234`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return write{Method: "DELETE", Path: pathFor("/valueips/{vipid}/cache", args[0]),
				What: "VALUE-IP " + args[0] + " のキャッシュを削除"}.run(cmd)
		},
	}
	return group("valueips", "VALUE-IP（コアサーバーと組み合わせるサービス）", "", list, get, create, expiration, setting, purge)
}

func init() {
	rootCmd.AddCommand(newTransfersCmd(), newPrivateNSCmd(), newLogsCmd(), newServersCmd(), newValueIPsCmd())
}
