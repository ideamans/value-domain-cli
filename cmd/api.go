package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ideamans/value-domain-cli/internal/output"
	"github.com/ideamans/value-domain-cli/internal/vdapi"
)

var (
	apiMethod string
	apiData   string
	apiQuery  []string
)

var apiCmd = &cobra.Command{
	Use:   "api <path>",
	Short: "Value Domain API に生のリクエストを送る",
	Long: `解決済みの認証情報で、任意のエンドポイントを直接叩きます。
専用サブコマンドが無いエンドポイントのための逃げ道です。

パスは /v1 を除いた部分（例: /domains）。リクエストボディは JSON で、
-d '{"years":1}'、-d @body.json、-d @-（標準入力）で渡します。

応答は API の封筒（results / paging / request_id）をそのまま出力します。
書き込み（GET 以外）は --dry-run で送信内容を確認でき、送信時は stderr に
どのアカウントで送るかを出します。専用コマンドにある料金・取り消し不能の
確認（--yes）や DNS の差分表示はここには無いので、専用コマンドがあるものは
そちらを使ってください。`,
	Example: `  vd api /domains -q limit=5
  vd api /domains/example.com/dns
  vd api -X PUT /domains/example.com/autorenew -d '{"autorenew_domain":10}' --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		path = strings.TrimPrefix(path, "/v1")
		method := strings.ToUpper(apiMethod)

		query := url.Values{}
		for _, kv := range apiQuery {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("-q は key=value の形で指定してください（指定値: %q）", kv)
			}
			query.Add(k, v)
		}
		var body json.RawMessage
		if apiData != "" {
			var err error
			if strings.HasPrefix(apiData, "@") {
				body, err = readJSONFile(apiData[1:], "リクエストボディ")
			} else {
				body = json.RawMessage(bytes.TrimSpace([]byte(apiData)))
				if !json.Valid(body) {
					err = fmt.Errorf("-d の値が JSON として読めません")
				}
			}
			if err != nil {
				return err
			}
		}

		c, creds, err := client()
		if err != nil {
			return err
		}
		if method != "GET" {
			output.Notice("認証: %s / %s %s", creds.Source, method, path)
			if dryRun {
				var b any
				if body != nil {
					b = body
				}
				return showDryRun(creds, write{Method: method, Path: path + encodeQuery(query), Body: b, What: "api " + method + " " + path})
			}
		}
		req := vdapi.Request{Method: method, Path: path, Query: query}
		if body != nil {
			req.Body = body
		}
		resp, err := c.Do(cmd.Context(), req)
		if err != nil {
			return err
		}
		v, err := decode(resp.Raw)
		if err != nil {
			return err
		}
		return output.JSON(out(), mask(v))
	},
}

func encodeQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

func init() {
	apiCmd.Flags().StringVarP(&apiMethod, "method", "X", "GET", "HTTPメソッド（GET / POST / PUT / DELETE）")
	apiCmd.Flags().StringVarP(&apiData, "data", "d", "", "JSONのリクエストボディ。@file でファイル、@- で標準入力")
	apiCmd.Flags().StringArrayVarP(&apiQuery, "query", "q", nil, "クエリパラメータ key=value（複数可）")
	rootCmd.AddCommand(apiCmd)
}
