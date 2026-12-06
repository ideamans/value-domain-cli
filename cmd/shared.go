package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/config"
	"github.com/ideamans/value-domain-cli/internal/output"
	"github.com/ideamans/value-domain-cli/internal/vdapi"
)

// client resolves credentials and builds an API client. Every command that
// talks to Value Domain starts here, so the resolution order is applied in
// exactly one place.
func client() (*vdapi.Client, *config.Credentials, error) {
	creds, err := config.Resolve(apiKeyFlag, profileFlag)
	if err != nil {
		return nil, nil, err
	}
	c := vdapi.New(creds)
	c.SetTimeout(time.Duration(timeoutFlag) * time.Second)
	c.SetRetries(retriesFlag)
	return c, creds, nil
}

func format() (output.Format, error) { return output.Parse(formatFlag) }

// out is stdout. Results go here and nothing else does.
func out() io.Writer { return os.Stdout }

// emit writes v as JSON when --format json is in effect, and otherwise calls
// text.
func emit(v any, text func(w io.Writer)) error {
	f, err := format()
	if err != nil {
		return err
	}
	if f == output.FormatJSON {
		return output.JSON(out(), v)
	}
	text(out())
	return nil
}

// decode turns raw JSON into generic values, keeping numbers exact.
func decode(raw json.RawMessage) (any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// secretKeys are fields the API returns that grant control of a domain: the
// transfer authcode moves the domain to another registrar, and the dynamic DNS
// password rewrites its records. They are masked unless --reveal is given, in
// every format, because json output is exactly what gets pasted into a chat.
var secretKeys = map[string]bool{"authcode": true, "password": true}

const masked = "********（--reveal で表示）"

// normalize smooths over two quirks of the API's responses: "ns" arrays are
// padded to five slots with empty strings, and empty values are otherwise
// indistinguishable from real ones in a table. It drops the padding.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if k == "ns" {
				if arr, ok := val.([]any); ok {
					kept := []any{}
					for _, x := range arr {
						if s, ok := x.(string); ok && strings.TrimSpace(s) == "" {
							continue
						}
						kept = append(kept, x)
					}
					t[k] = kept
					continue
				}
			}
			t[k] = normalize(val)
		}
		return t
	case []any:
		for i := range t {
			t[i] = normalize(t[i])
		}
		return t
	default:
		return v
	}
}

func mask(v any) any {
	if revealFlag {
		return v
	}
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, val := range t {
			if secretKeys[k] {
				if s, ok := val.(string); ok && s == "" {
					m[k] = val
				} else {
					m[k] = masked
				}
				continue
			}
			m[k] = mask(val)
		}
		return m
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = mask(val)
		}
		return out
	default:
		return v
	}
}

// cell renders one value for a table or key/value line.
func cell(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	case []any:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			parts = append(parts, cell(x))
		}
		return strings.Join(parts, ",")
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

// flatten turns nested objects into dotted keys, in sorted order.
func flatten(prefix string, v any, into *[][2]string) {
	m, ok := v.(map[string]any)
	if !ok {
		*into = append(*into, [2]string{prefix, cell(v)})
		return
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		flatten(key, m[k], into)
	}
}

// renderObject prints a single result: the preferred keys first, then the
// rest in sorted order, nested objects flattened to dotted keys.
func renderObject(w io.Writer, v any, first []string) {
	m, ok := v.(map[string]any)
	if !ok {
		fmt.Fprintln(w, cell(v))
		return
	}
	var pairs [][2]string
	done := map[string]bool{}
	for _, k := range first {
		if val, ok := m[k]; ok {
			flatten(k, val, &pairs)
			done[k] = true
		}
	}
	rest := map[string]any{}
	for k, val := range m {
		if !done[k] {
			rest[k] = val
		}
	}
	flatten("", rest, &pairs)
	// KeyValue skips empty values; show them as "-" so a missing setting is
	// visible rather than silently absent.
	for i := range pairs {
		if pairs[i][1] == "" {
			pairs[i][1] = "-"
		}
	}
	output.KeyValue(w, pairs)
}

// renderTable prints a list with the given columns.
func renderTable(w io.Writer, items []any, cols []string) {
	rows := make([][]string, 0, len(items))
	for _, it := range items {
		m, _ := it.(map[string]any)
		row := make([]string, len(cols))
		for i, c := range cols {
			row[i] = output.Truncate(cell(m[c]), 60)
		}
		rows = append(rows, row)
	}
	output.Table(w, cols, rows)
}

// listResult is the json shape of every list command: the items plus the
// paging the API reported, so a caller can tell a partial page from the whole.
type listResult struct {
	Results []any         `json:"results"`
	Paging  *vdapi.Paging `json:"paging,omitempty"`
	Count   int           `json:"count"`
}

func emitList(raw []json.RawMessage, paging *vdapi.Paging, cols []string) error {
	items := make([]any, 0, len(raw))
	for _, r := range raw {
		v, err := decode(r)
		if err != nil {
			return err
		}
		items = append(items, mask(normalize(v)))
	}
	res := listResult{Results: items, Paging: paging, Count: len(items)}
	return emit(res, func(w io.Writer) {
		if len(items) == 0 {
			fmt.Fprintln(w, "（0件）")
			return
		}
		renderTable(w, items, cols)
		if paging != nil && paging.Max > len(items) {
			output.Notice("%d件中 %d件を表示（--all で全件、--page で続き）", paging.Max, len(items))
		}
	})
}

func emitObject(raw json.RawMessage, first []string) error {
	v, err := decode(raw)
	if err != nil {
		return err
	}
	v = mask(normalize(v))
	return emit(v, func(w io.Writer) { renderObject(w, v, first) })
}

// pathFor substitutes {placeholders} with path-escaped arguments.
func pathFor(tmpl string, args ...string) string {
	p := tmpl
	for _, a := range args {
		i := strings.Index(p, "{")
		j := strings.Index(p, "}")
		if i < 0 || j < i {
			break
		}
		p = p[:i] + url.PathEscape(strings.TrimSpace(a)) + p[j+1:]
	}
	return p
}

// listOpts holds the pagination flags of one list command.
type listOpts struct{ vdapi.ListOptions }

func (o *listOpts) register(cmd *cobra.Command) {
	cmd.Flags().IntVar(&o.Limit, "limit", 0, "1ページの件数（既定はAPIに任せる）")
	cmd.Flags().IntVar(&o.Page, "page", 0, "ページ番号（1始まり）")
	cmd.Flags().StringVar(&o.Order, "order", "", "並び順: asc | desc")
	cmd.Flags().BoolVar(&o.All, "all", false, "全ページをたどって全件を取得する")
}

func (o *listOpts) validate() error {
	if o.Order != "" && !strings.EqualFold(o.Order, "asc") && !strings.EqualFold(o.Order, "desc") {
		return fmt.Errorf("--order は asc か desc です（指定値: %q）", o.Order)
	}
	if o.Limit < 0 || o.Page < 0 {
		return errors.New("--limit と --page は正の数で指定してください")
	}
	return nil
}

// newList builds a "list" leaf for a paginated collection.
func newList(use, short, long, path string, cols []string, example string) *cobra.Command {
	var o listOpts
	c := &cobra.Command{
		Use:     use,
		Short:   short,
		Long:    long,
		Example: example,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := o.validate(); err != nil {
				return err
			}
			cl, _, err := client()
			if err != nil {
				return err
			}
			items, paging, err := cl.List(cmd.Context(), path, nil, o.ListOptions)
			if err != nil {
				return err
			}
			return emitList(items, paging, cols)
		},
	}
	o.register(c)
	return c
}

// newGet builds a "get" leaf for one object addressed by positional args.
func newGet(use, short, long, pathTmpl string, nargs int, first []string, example string) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Short:   short,
		Long:    long,
		Example: example,
		Args:    cobra.ExactArgs(nargs),
		RunE: func(cmd *cobra.Command, args []string) error {
			cl, _, err := client()
			if err != nil {
				return err
			}
			resp, err := cl.Get(cmd.Context(), pathFor(pathTmpl, args...), nil)
			if err != nil {
				return err
			}
			return emitObject(resp.Results, first)
		},
	}
}

// write describes one mutating request.
type write struct {
	Method string
	Path   string
	Body   any
	// What is a one-line description of the effect, shown in notices, dry runs
	// and the --yes gate.
	What string
	// Gate requires --yes: anything that charges money, gives a domain away,
	// or deletes something.
	Gate bool
	// Charges marks requests that bill the account.
	Charges bool
	// First lists the result keys shown first in text output.
	First []string
	// Render, when set, prints the results instead of the generic renderer.
	Render func(results json.RawMessage) error
}

// run performs a write with the house safety sequence: name the account on
// stderr, honour --dry-run, require --yes when gated, then send.
func (wr write) run(cmd *cobra.Command) error {
	cl, creds, err := client()
	if err != nil {
		return err
	}
	output.Notice("認証: %s / %s", creds.Source, wr.What)
	if dryRun {
		return showDryRun(creds, wr)
	}
	if wr.Gate && !assumeYes {
		reason := "この操作は取り消せません"
		if wr.Charges {
			reason = "この操作は料金が発生します"
		}
		return fmt.Errorf("%s: %s\n実行するなら --yes を付けてください（--dry-run で送信内容を確認できます）", reason, wr.What)
	}
	resp, err := cl.Do(cmd.Context(), vdapi.Request{Method: wr.Method, Path: wr.Path, Body: wr.Body})
	if err != nil {
		return err
	}
	if resp.RequestID != "" {
		output.Notice("request_id: %s", resp.RequestID)
	}
	if wr.Render != nil {
		return wr.Render(resp.Results)
	}
	return emitObject(resp.Results, wr.First)
}

// showDryRun prints the request that would have been sent.
func showDryRun(creds *config.Credentials, wr write) error {
	var body any
	if wr.Body != nil {
		raw, err := json.Marshal(wr.Body)
		if err != nil {
			return err
		}
		body, _ = decode(raw)
	}
	plan := map[string]any{
		"dry_run": true,
		"auth":    creds.Source,
		"method":  wr.Method,
		"url":     creds.APIBase + wr.Path,
		"what":    wr.What,
		"body":    mask(body),
		"charges": wr.Charges,
		"gated":   wr.Gate,
	}
	return emit(plan, func(w io.Writer) {
		fmt.Fprintln(w, "DRY RUN — 送信しません")
		output.KeyValue(w, [][2]string{
			{"認証", creds.Source},
			{"操作", wr.What},
			{"request", wr.Method + " " + creds.APIBase + wr.Path},
		})
		if wr.Charges {
			fmt.Fprintln(w, "※ 料金が発生する操作です（実行には --yes が必要）")
		} else if wr.Gate {
			fmt.Fprintln(w, "※ 取り消せない操作です（実行には --yes が必要）")
		}
		if body != nil {
			b, _ := json.MarshalIndent(mask(body), "", "  ")
			fmt.Fprintln(w, "body:")
			fmt.Fprintln(w, string(b))
		}
	})
}

// addYes registers --yes on a command that is gated.
func addYes(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&assumeYes, "yes", false, "料金が発生する・取り消せない操作を確認なしで実行する")
}

// readText resolves a value given inline, from a file, or from stdin ("-").
func readText(inline, file, what string) (string, error) {
	switch {
	case file == "-":
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case file != "":
		data, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case inline != "":
		return inline, nil
	default:
		return "", fmt.Errorf("%sが空です。ファイル（- で標準入力）で渡してください", what)
	}
}

// readJSONFile loads a JSON document from a file or stdin ("-").
func readJSONFile(file, what string) (json.RawMessage, error) {
	text, err := readText("", file, what)
	if err != nil {
		return nil, err
	}
	raw := json.RawMessage(bytes.TrimSpace([]byte(text)))
	if !json.Valid(raw) {
		return nil, fmt.Errorf("%s が JSON として読めません", file)
	}
	return raw, nil
}

// onOff parses on/off style flags into the API's 1/0.
func onOff(name, v string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "1", "true", "yes", "enable", "enabled":
		return 1, nil
	case "off", "0", "false", "no", "disable", "disabled":
		return 0, nil
	}
	return 0, fmt.Errorf("--%s は on か off で指定してください（指定値: %q）", name, v)
}

// group builds a parent command that only holds subcommands.
func group(use, short, long string, children ...*cobra.Command) *cobra.Command {
	g := &cobra.Command{Use: use, Short: short, Long: long, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
	g.AddCommand(children...)
	return g
}
