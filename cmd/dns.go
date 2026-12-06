package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/dnsrec"
	"github.com/ideamans/value-domain-cli/internal/output"
	"github.com/ideamans/value-domain-cli/internal/vdapi"
)

// zone is the DNS settings object shared by /domains/{d}/dns and /freedns/{d}.
type zone struct {
	DomainID   json.Number `json:"domainid"`
	DomainName string      `json:"domainname"`
	NSType     string      `json:"ns_type,omitempty"`
	Records    string      `json:"records"`
	TTL        json.Number `json:"ttl"`
}

// zoneKind distinguishes registered domains from free-nameserver zones; the
// two share the records format but not the paths or ns_type.
type zoneKind struct {
	cmd     string // "dns" or "freedns"
	getPath string
	putPath string
	hasNS   bool
}

var domainZone = zoneKind{cmd: "dns", getPath: "/domains/{domain}/dns", putPath: "/domains/{domain}/dns", hasNS: true}
var freeZone = zoneKind{cmd: "freedns", getPath: "/freedns/{domain}", putPath: "/freedns/{domain}", hasNS: false}

func (k zoneKind) fetch(ctx context.Context, cl *vdapi.Client, domain string) (*zone, error) {
	resp, err := cl.Get(ctx, pathFor(k.getPath, domain), nil)
	if err != nil {
		return nil, err
	}
	var z zone
	if err := json.Unmarshal(resp.Results, &z); err != nil {
		return nil, fmt.Errorf("DNS設定を読めませんでした: %w", err)
	}
	return &z, nil
}

const nsTypeHelp = `ns_type（どのネームサーバー群の設定か）:
  valuedomain1   ns1〜ns5.value-domain.com
  valuedomain11  ns11〜ns13.value-domain.com
API で読み書きできるのはこの2つだけです。他社のネームサーバーや gmo / enom
のネームサーバーを使っているドメインでは、GET は valuedomain11 の内容を返し
ますが、それは**実際には使われていない**設定です（vd nameservers get で委任先を確認）。`

const recordsHelp = `records はゾーン全体を1つの文字列にしたもので、1行1レコード
「<タイプ> <名前> <値>」です。名前の @ はドメイン自身、* はワイルドカード。

  a @ 192.0.2.1
  a www 192.0.2.1
  cname blog example.github.io.
  mx mail.example.com. 10
  txt @ "v=spf1 include:_spf.example.net ~all"

**PUT はゾーン全体の差し替えです。** 1行足すつもりで1行だけ送ると、他の
レコードがすべて消えます。1件ずつの変更は vd ` + "%s" + ` add / remove を使ってください
（現在の設定を読んでから書き戻します）。`

// emitZone prints a zone: json carries the raw text plus the parsed records,
// text shows a table.
func emitZone(z *zone, k zoneKind, recordsOnly bool) error {
	recs := dnsrec.Parse(z.Records)
	parsed := make([]dnsrec.Record, 0, len(recs))
	for _, r := range recs {
		if r.Type != "" {
			parsed = append(parsed, r)
		}
	}
	if recordsOnly {
		f, err := format()
		if err != nil {
			return err
		}
		if f == output.FormatJSON {
			return output.JSON(out(), parsed)
		}
		if z.Records != "" {
			fmt.Fprintln(out(), strings.TrimRight(z.Records, "\n"))
		}
		return nil
	}
	v := map[string]any{"domainid": z.DomainID, "domainname": z.DomainName, "records": z.Records,
		"ttl": z.TTL, "parsed": parsed}
	if k.hasNS {
		v["ns_type"] = z.NSType
	}
	return emit(v, func(w io.Writer) {
		pairs := [][2]string{{"domainname", z.DomainName}}
		if k.hasNS {
			pairs = append(pairs, [2]string{"ns_type", z.NSType})
		}
		pairs = append(pairs, [2]string{"ttl", z.TTL.String()})
		output.KeyValue(w, pairs)
		fmt.Fprintln(w)
		if len(parsed) == 0 {
			fmt.Fprintln(w, "（レコードなし）")
			return
		}
		rows := make([][]string, 0, len(parsed))
		for _, r := range parsed {
			rows = append(rows, []string{r.Type, r.Name, r.Value})
		}
		output.Table(w, []string{"type", "name", "value"}, rows)
	})
}

// warnIfNotDelegated tells the user when Value Domain's DNS settings are not
// what the world sees, because the domain is delegated elsewhere. Editing them
// is harmless but has no visible effect — the classic "I changed it and
// nothing happened".
func warnIfNotDelegated(ctx context.Context, cl *vdapi.Client, domain string) {
	resp, err := cl.Get(ctx, pathFor("/domains/{domain}/nameserver", domain), nil)
	if err != nil {
		return
	}
	var ns struct {
		NS []string `json:"ns"`
	}
	if json.Unmarshal(resp.Results, &ns) != nil {
		return
	}
	var set []string
	for _, n := range ns.NS {
		if strings.TrimSpace(n) != "" {
			set = append(set, n)
		}
	}
	if len(set) == 0 {
		output.Notice("注意: %s のネームサーバーが Value Domain に登録されていません（委任先が不明です）", domain)
		return
	}
	ns.NS = set
	for _, n := range ns.NS {
		if strings.Contains(strings.ToLower(n), "value-domain.com") {
			return
		}
	}
	output.Notice("注意: %s のネームサーバーは %s です。Value Domain の DNS 設定は今は使われていません（変更しても名前解決は変わりません）",
		domain, strings.Join(ns.NS, ", "))
}

// putZone shows the diff, then writes the new records text back.
func putZone(cmd *cobra.Command, k zoneKind, domain string, cur *zone, newRecords string, nsType string, ttl int, gateOnRemoval bool) error {
	removed, added := dnsrec.Diff(cur.Records, newRecords)
	curTTL, _ := cur.TTL.Int64()
	ttlChanged := ttl > 0 && int64(ttl) != curTTL
	nsChanged := k.hasNS && nsType != "" && nsType != cur.NSType
	if len(removed) == 0 && len(added) == 0 && !ttlChanged && !nsChanged {
		output.Notice("変更はありません（%s の現在の設定と同じ）", domain)
		return emitZone(cur, k, false)
	}
	for _, l := range removed {
		output.Notice("- %s", l)
	}
	for _, l := range added {
		output.Notice("+ %s", l)
	}
	if ttlChanged {
		output.Notice("ttl: %d → %d", curTTL, ttl)
	}
	body := map[string]any{"records": newRecords}
	if ttl > 0 {
		body["ttl"] = ttl
	} else if curTTL > 0 {
		body["ttl"] = curTTL
	}
	if k.hasNS {
		if nsType == "" {
			nsType = cur.NSType
		}
		if nsType == "" {
			nsType = "valuedomain1"
		}
		if nsChanged {
			output.Notice("ns_type: %s → %s", cur.NSType, nsType)
		}
		body["ns_type"] = nsType
	}
	what := fmt.Sprintf("%s の DNS 設定を変更（-%d行 +%d行）", domain, len(removed), len(added))
	return write{Method: "PUT", Path: pathFor(k.putPath, domain), Body: body,
		Gate: gateOnRemoval && len(removed) > 0, What: what,
		Render: func(raw json.RawMessage) error {
			var z zone
			if err := json.Unmarshal(raw, &z); err != nil {
				return emitObject(raw, nil)
			}
			return emitZone(&z, k, false)
		}}.run(cmd)
}

func zoneCommands(k zoneKind) []*cobra.Command {
	var recordsOnly bool
	get := &cobra.Command{
		Use:   "get <domain>",
		Short: "DNSレコードを表示する",
		Long: fmt.Sprintf("ゾーンの設定を表示します（GET %s）。\n\n%s\n\n--records-only でレコードの本文だけを出します（ファイルに保存して編集し、set --records-file で戻す用）。",
			k.getPath, fmt.Sprintf(recordsHelp, k.cmd)),
		Example: fmt.Sprintf(`  vd %[1]s get example.com
  vd %[1]s get example.com --records-only > zone.txt
  vd %[1]s get example.com --format json | jq '.parsed[] | select(.type=="txt")'`, k.cmd),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cl, _, err := client()
			if err != nil {
				return err
			}
			z, err := k.fetch(cmd.Context(), cl, args[0])
			if err != nil {
				return err
			}
			if k.hasNS {
				warnIfNotDelegated(cmd.Context(), cl, args[0])
			}
			return emitZone(z, k, recordsOnly)
		},
	}
	get.Flags().BoolVar(&recordsOnly, "records-only", false, "レコードの本文だけを出力する")

	var addTTL int
	add := &cobra.Command{
		Use:   "add <domain> <type> <name> <value...>",
		Short: "レコードを1件足す（他のレコードは保つ）",
		Long: `現在の設定を読み、レコードを1行足して書き戻します。同じ行が既にあれば何もしません。
変更点は stderr に差分（+ / -）で出ます。--dry-run で送信前に確認できます。

値に空白を含むもの（TXT）はクォートしてそのまま渡します。`,
		Example: fmt.Sprintf(`  vd %[1]s add example.com a www 192.0.2.10
  vd %[1]s add example.com txt @ '"google-site-verification=abc123"'
  vd %[1]s add example.com mx mail.example.com. 10 --dry-run`, k.cmd),
		Args: cobra.MinimumNArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			rec := dnsrec.Record{Type: strings.ToLower(args[1]), Name: args[2], Value: strings.Join(args[3:], " ")}
			if err := dnsrec.Validate(rec); err != nil {
				return err
			}
			if !dnsrec.Known[rec.Type] {
				output.Notice("注意: %q は見慣れないレコードタイプです（綴りを確かめてください）", rec.Type)
			}
			cl, _, err := client()
			if err != nil {
				return err
			}
			cur, err := k.fetch(cmd.Context(), cl, args[0])
			if err != nil {
				return err
			}
			if k.hasNS {
				warnIfNotDelegated(cmd.Context(), cl, args[0])
			}
			recs, _ := dnsrec.Add(dnsrec.Parse(cur.Records), rec)
			return putZone(cmd, k, args[0], cur, dnsrec.Format(recs), "", addTTL, false)
		},
	}
	add.Flags().IntVar(&addTTL, "ttl", 0, "ゾーンのTTLも変える（秒。ゾーン全体に1つ）")

	var rmAll bool
	remove := &cobra.Command{
		Use:   "remove <domain> <type> <name> [<value...>]",
		Short: "レコードを消す（他のレコードは保つ）",
		Long: `現在の設定を読み、一致するレコードを消して書き戻します。

値を渡すとその行だけを消します。値を省くと、そのタイプと名前の行が1つだけの
ときに消し、複数あるときは止まります（全部消すなら --all）。`,
		Example: fmt.Sprintf(`  vd %[1]s remove example.com a www 192.0.2.10
  vd %[1]s remove example.com txt _old --all --dry-run`, k.cmd),
		Args: cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			typ, name, value := strings.ToLower(args[1]), args[2], strings.Join(args[3:], " ")
			cl, _, err := client()
			if err != nil {
				return err
			}
			cur, err := k.fetch(cmd.Context(), cl, args[0])
			if err != nil {
				return err
			}
			kept, removed := dnsrec.Remove(dnsrec.Parse(cur.Records), typ, name, value)
			if len(removed) == 0 {
				return fmt.Errorf("%s に一致するレコードがありません: %s %s %s（vd %s get %s で確認）", args[0], typ, name, value, k.cmd, args[0])
			}
			if value == "" && len(removed) > 1 && !rmAll {
				lines := make([]string, 0, len(removed))
				for _, r := range removed {
					lines = append(lines, "  "+r.Line())
				}
				return fmt.Errorf("%s %s に一致する行が %d 件あります。値を指定するか、全部消すなら --all を付けてください:\n%s",
					typ, name, len(removed), strings.Join(lines, "\n"))
			}
			return putZone(cmd, k, args[0], cur, dnsrec.Format(kept), "", 0, false)
		},
	}
	remove.Flags().BoolVar(&rmAll, "all", false, "値を省いたとき、一致する行をすべて消す")

	var setFile, setNSType string
	var setTTL int
	set := &cobra.Command{
		Use:   "set <domain>",
		Short: "ゾーン全体を差し替える",
		Long: fmt.Sprintf(`レコードを、渡したファイルの中身に丸ごと差し替えます（PUT %s）。

%s

差分は stderr に出ます。**消える行が1行でもあると --yes が要ります。**
--dry-run で差分を見てから送ってください。`, k.putPath, fmt.Sprintf(recordsHelp, k.cmd)),
		Example: fmt.Sprintf(`  vd %[1]s get example.com --records-only > zone.txt
  # zone.txt を編集
  vd %[1]s set example.com --records-file zone.txt --dry-run
  vd %[1]s set example.com --records-file zone.txt --yes`, k.cmd),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if setFile == "" {
				return errors.New("--records-file でレコードのファイルを指定してください（- で標準入力）")
			}
			text, err := readText("", setFile, "レコード")
			if err != nil {
				return err
			}
			recs := dnsrec.Parse(text)
			for _, r := range recs {
				if r.Type == "" && strings.TrimSpace(r.Raw) != "" {
					return fmt.Errorf("「<タイプ> <名前> <値>」になっていない行があります: %q", r.Raw)
				}
			}
			if setNSType != "" && setNSType != "valuedomain1" && setNSType != "valuedomain11" {
				return fmt.Errorf("--ns-type は valuedomain1 か valuedomain11 です（指定値: %q）", setNSType)
			}
			cl, _, err := client()
			if err != nil {
				return err
			}
			cur, err := k.fetch(cmd.Context(), cl, args[0])
			if err != nil {
				return err
			}
			if k.hasNS {
				warnIfNotDelegated(cmd.Context(), cl, args[0])
			}
			return putZone(cmd, k, args[0], cur, dnsrec.Format(recs), setNSType, setTTL, true)
		},
	}
	set.Flags().StringVar(&setFile, "records-file", "", "レコードのファイル（- で標準入力）")
	set.Flags().IntVar(&setTTL, "ttl", 0, "TTL（秒。省くと現在の値）")
	if k.hasNS {
		set.Flags().StringVar(&setNSType, "ns-type", "", "valuedomain1 | valuedomain11（省くと現在の値）")
	}
	addYes(set)
	return []*cobra.Command{get, add, remove, set}
}

func newDNSCmd() *cobra.Command {
	list := newList("list", "全ドメインのDNS設定", `全ドメインの DNS 設定です（GET /domains/dns）。`+"\n\n"+nsTypeHelp,
		"/domains/dns", []string{"domainid", "domainname", "ns_type", "ttl"}, "  vd dns list --all --format json")
	children := append([]*cobra.Command{list}, zoneCommands(domainZone)...)
	return group("dns", "Value Domain で取得したドメインのDNSレコード",
		"Value Domain のネームサーバーに置く DNS レコードを扱います。\n\n"+nsTypeHelp+"\n\n"+fmt.Sprintf(recordsHelp, "dns"), children...)
}

func newFreeDNSCmd() *cobra.Command {
	list := newList("list", "無料ネームサーバーのゾーン一覧", "無料ネームサーバーに登録したゾーンの一覧です（GET /freedns）。",
		"/freedns", []string{"domainid", "domainname", "ttl"}, "  vd freedns list")

	var auth string
	create := &cobra.Command{
		Use:   "create <domain>",
		Short: "他社で取ったドメインを無料ネームサーバーに仮登録する",
		Long: `他社管理のドメインを Value Domain の無料ネームサーバーで使うための仮登録です
（POST /freedns/{domain}）。仮登録の後、選んだ方法で所有者の認証（本登録）が要ります。

--auth（所有者の認証方法）: RFD_TXT（TXTレコード）/ RFD_MAIL（メール）/
RFD_WEB（ウェブ）/ RFD_NS（ネームサーバー）`,
		Example: `  vd freedns create example.org --auth RFD_TXT`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sld, tld, err := splitDomain(args[0])
			if err != nil {
				return err
			}
			a := strings.ToUpper(auth)
			switch a {
			case "RFD_TXT", "RFD_MAIL", "RFD_WEB", "RFD_NS":
			default:
				return fmt.Errorf("--auth は RFD_TXT / RFD_MAIL / RFD_WEB / RFD_NS のどれかです（指定値: %q）", auth)
			}
			return write{Method: "POST", Path: pathFor("/freedns/{domain}", args[0]),
				Body: map[string]any{"sld": sld, "tld": tld, "auth": a},
				What: args[0] + " を無料ネームサーバーに仮登録", First: []string{"domainname", "records"}}.run(cmd)
		},
	}
	create.Flags().StringVar(&auth, "auth", "RFD_TXT", "所有者の認証方法")

	del := &cobra.Command{
		Use:     "delete <domain>",
		Short:   "無料ネームサーバーのゾーンを消す",
		Long:    "無料ネームサーバーからゾーンを消します（DELETE /freedns/{domain}）。レコードはすべて失われます。--yes が要ります。",
		Example: `  vd freedns delete example.org --yes`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return write{Method: "DELETE", Path: pathFor("/freedns/{domain}", args[0]), Gate: true,
				What: args[0] + " の無料ネームサーバーのゾーンを削除"}.run(cmd)
		},
	}
	addYes(del)

	var user, msg string
	ownSet := &cobra.Command{
		Use:     "set <domain>",
		Short:   "ゾーンを別の Value Domain ユーザーへ譲る",
		Long:    "無料ネームサーバーのゾーンの所有権を別ユーザーへ移します（PUT /freedns/{domain}/localtransfer）。--yes が要ります。",
		Example: `  vd freedns ownership set example.org --username other-user --dry-run`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if user == "" {
				return errors.New("--username で譲り先のユーザー名を指定してください")
			}
			body := map[string]any{"username": user}
			if msg != "" {
				body["message"] = msg
			}
			return write{Method: "PUT", Path: pathFor("/freedns/{domain}/localtransfer", args[0]), Body: body, Gate: true,
				What: fmt.Sprintf("%s（無料ネームサーバー）をユーザー %s へ譲る", args[0], user)}.run(cmd)
		},
	}
	ownSet.Flags().StringVar(&user, "username", "", "譲り先の Value Domain ユーザー名")
	ownSet.Flags().StringVar(&msg, "message", "", "譲り先に表示するメッセージ")
	addYes(ownSet)
	ownership := group("ownership", "無料ネームサーバーのゾーンの所有者", "",
		newList("list", "ゾーンの所有者（全件）", "GET /freedns/localtransfer", "/freedns/localtransfer",
			[]string{"domainid", "domainname", "username"}, "  vd freedns ownership list"),
		newGet("get <domain>", "ゾーンの所有者（1件）", "GET /freedns/{domain}/localtransfer", "/freedns/{domain}/localtransfer", 1,
			[]string{"domainname", "username"}, "  vd freedns ownership get example.org"),
		ownSet)

	children := append([]*cobra.Command{list, create}, zoneCommands(freeZone)...)
	children = append(children, del, ownership)
	return group("freedns", "無料ネームサーバー（他社で取ったドメインのDNS）",
		"他社で取得したドメインを Value Domain のネームサーバーで運用するための無料ネームサーバーです。\n"+
			"レコードの書式は vd dns と同じです（ns_type はありません）。", children...)
}

func init() { rootCmd.AddCommand(newDNSCmd(), newFreeDNSCmd()) }
