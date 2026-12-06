// Package vdapi is a thin client for the Value Domain API v1
// (https://www.value-domain.com/api/doc/domain/).
//
// It knows nothing about cobra: it takes already-resolved credentials and
// returns raw JSON or a typed error. Everything user-facing — flags,
// formatting, confirmation gates — lives in package cmd.
package vdapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ideamans/value-domain-cli/internal/config"
)

// UserAgent identifies this CLI to Value Domain.
const UserAgent = "value-domain-cli (+https://github.com/ideamans/value-domain-cli)"

// Client talks to the Value Domain API.
type Client struct {
	key     string
	base    string
	http    *http.Client
	retries int
}

// New builds a client from resolved credentials.
func New(creds *config.Credentials) *Client {
	base := creds.APIBase
	if base == "" {
		base = config.DefaultAPIBase
	}
	return &Client{
		key:     creds.APIKey,
		base:    strings.TrimRight(base, "/"),
		http:    &http.Client{Timeout: 60 * time.Second},
		retries: 3,
	}
}

// SetTimeout overrides the per-request timeout.
func (c *Client) SetTimeout(d time.Duration) {
	if d > 0 {
		c.http.Timeout = d
	}
}

// SetRetries overrides how many times a retryable failure is retried.
func (c *Client) SetRetries(n int) {
	if n >= 0 {
		c.retries = n
	}
}

// Base returns the API root in use.
func (c *Client) Base() string { return c.base }

// ErrorDetail is one entry of the API's "errors" member.
type ErrorDetail struct {
	Code       int    `json:"code"`
	Message    string `json:"message"`
	DomainID   any    `json:"domainid,omitempty"`
	DomainName string `json:"domainname,omitempty"`
}

// Error is a failed API call. Value Domain answers with
// {"errors": {...}} for one target and {"errors": [{...}, ...]} for
// multi-target endpoints such as /domainsearch; both are normalised here.
type Error struct {
	StatusCode int `json:"-"`
	Details    []ErrorDetail
	RequestID  string
	Body       string
	Method     string
	Path       string
}

func (e *Error) Error() string {
	var parts []string
	for _, d := range e.Details {
		msg := strings.TrimSpace(strings.ReplaceAll(d.Message, "<br>", " "))
		msg = strings.Join(strings.Fields(msg), " ")
		if d.DomainName != "" {
			msg = d.DomainName + ": " + msg
		}
		parts = append(parts, msg)
	}
	msg := strings.Join(parts, "; ")
	if msg == "" {
		msg = strings.TrimSpace(e.Body)
	}
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	s := fmt.Sprintf("Value Domain API %s %s: HTTP %d: %s", e.Method, e.Path, e.StatusCode, msg)
	if e.RequestID != "" {
		s += " (request_id=" + e.RequestID + ")"
	}
	return s
}

// Request is one API call.
type Request struct {
	Method string
	Path   string // relative to the API base, with a leading slash
	Query  url.Values
	Body   any // marshalled as JSON when non-nil; json.RawMessage is sent as-is
}

// Response is a decoded API envelope.
type Response struct {
	StatusCode int             `json:"-"`
	Raw        []byte          `json:"-"`
	Results    json.RawMessage `json:"results"`
	Paging     *Paging         `json:"paging,omitempty"`
	RequestID  string          `json:"request_id"`
}

// Paging is the "paging" member of list responses. Max is the TOTAL number of
// items, not the number of pages.
type Paging struct {
	Max   int `json:"max"`
	Limit int `json:"limit"`
	Page  int `json:"page"`
}

// Do sends one request.
//
// Retries are deliberately narrow. GET is retried on network errors, 429 and
// 502/503/504. Writes are retried on 429 only: a timed-out PUT
// /domains/{d}/expiration may already have charged the account, and sending it
// again would charge twice. HTTP 500 is never retried — Value Domain uses it
// for permanent, domain-specific failures (an expired domain answers
// "Error 1 has occurred."), so retrying only wastes time.
func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	endpoint := c.base + req.Path
	if len(req.Query) > 0 {
		endpoint += "?" + req.Query.Encode()
	}
	var body []byte
	if req.Body != nil {
		switch b := req.Body.(type) {
		case json.RawMessage:
			body = b
		case []byte:
			body = b
		default:
			var err error
			body, err = json.Marshal(req.Body)
			if err != nil {
				return nil, err
			}
		}
	}
	idempotent := req.Method == http.MethodGet

	for attempt := 0; ; attempt++ {
		var rdr io.Reader
		if body != nil {
			rdr = bytes.NewReader(body)
		}
		httpReq, err := http.NewRequestWithContext(ctx, req.Method, endpoint, rdr)
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Authorization", "Bearer "+c.key)
		httpReq.Header.Set("Accept", "application/json")
		httpReq.Header.Set("User-Agent", UserAgent)
		if body != nil {
			httpReq.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.http.Do(httpReq)
		if err != nil {
			if idempotent && attempt < c.retries && ctx.Err() == nil {
				time.Sleep(backoff(attempt))
				continue
			}
			if !idempotent {
				return nil, fmt.Errorf("%s %s: %w（書き込みは二重実行を避けるため再試行しません。vd logs list で実際に処理されたか確認してください）", req.Method, req.Path, err)
			}
			return nil, err
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}

		retryable := resp.StatusCode == http.StatusTooManyRequests ||
			(idempotent && (resp.StatusCode == http.StatusBadGateway ||
				resp.StatusCode == http.StatusServiceUnavailable ||
				resp.StatusCode == http.StatusGatewayTimeout))
		if retryable && attempt < c.retries {
			time.Sleep(backoff(attempt))
			continue
		}

		out := &Response{StatusCode: resp.StatusCode, Raw: data}
		decodeErr := json.Unmarshal(data, out)
		if resp.StatusCode >= 400 || hasErrors(data) {
			return nil, newAPIError(req, resp.StatusCode, data)
		}
		if decodeErr != nil && len(bytes.TrimSpace(data)) > 0 {
			return nil, fmt.Errorf("decode %s %s: %w", req.Method, req.Path, decodeErr)
		}
		return out, nil
	}
}

// Get is a convenience for GET requests.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (*Response, error) {
	return c.Do(ctx, Request{Method: http.MethodGet, Path: path, Query: query})
}

// ListOptions controls pagination.
type ListOptions struct {
	Limit int    // items per page; 0 = API default
	Page  int    // 1-based; 0 = API default
	Order string // ASC / DESC; "" = API default
	All   bool   // follow pages until paging.max is reached
}

// PageSize is the page size used when following every page.
const PageSize = 100

// List fetches a paginated collection and returns the concatenated results
// with the paging of the last page fetched.
func (c *Client) List(ctx context.Context, path string, extra url.Values, opt ListOptions) ([]json.RawMessage, *Paging, error) {
	q := url.Values{}
	for k, v := range extra {
		q[k] = v
	}
	limit := opt.Limit
	if opt.All && limit == 0 {
		limit = PageSize
	}
	if limit > 0 {
		q.Set("limit", fmt.Sprint(limit))
	}
	if opt.Order != "" {
		q.Set("order", strings.ToUpper(opt.Order))
	}
	page := opt.Page
	if page == 0 && opt.All {
		page = 1
	}
	var all []json.RawMessage
	var last *Paging
	for {
		if page > 0 {
			q.Set("page", fmt.Sprint(page))
		}
		resp, err := c.Get(ctx, path, q)
		if err != nil {
			return nil, nil, err
		}
		var items []json.RawMessage
		if len(resp.Results) > 0 && string(resp.Results) != "null" {
			if err := json.Unmarshal(resp.Results, &items); err != nil {
				return nil, nil, fmt.Errorf("decode results of %s: %w", path, err)
			}
		}
		all = append(all, items...)
		last = resp.Paging
		if !opt.All || last == nil || len(items) == 0 || len(all) >= last.Max {
			break
		}
		page++
	}
	if all == nil {
		all = []json.RawMessage{}
	}
	return all, last, nil
}

func hasErrors(body []byte) bool {
	var probe struct {
		Errors json.RawMessage `json:"errors"`
	}
	if json.Unmarshal(body, &probe) != nil {
		return false
	}
	s := strings.TrimSpace(string(probe.Errors))
	return s != "" && s != "null" && s != "[]" && s != "{}"
}

func newAPIError(req Request, status int, body []byte) *Error {
	e := &Error{StatusCode: status, Body: string(body), Method: req.Method, Path: req.Path}
	var env struct {
		Errors    json.RawMessage `json:"errors"`
		RequestID string          `json:"request_id"`
	}
	if json.Unmarshal(body, &env) == nil {
		e.RequestID = env.RequestID
		var one ErrorDetail
		var many []ErrorDetail
		switch {
		case json.Unmarshal(env.Errors, &many) == nil:
			e.Details = many
		case json.Unmarshal(env.Errors, &one) == nil:
			e.Details = []ErrorDetail{one}
		}
	}
	if status < 400 {
		// 200 with an errors member: report it as a failure all the same.
		e.StatusCode = status
		if len(e.Details) > 0 && e.Details[0].Code >= 400 {
			e.StatusCode = e.Details[0].Code
		}
	}
	return e
}

// IsStatus reports whether err is an API error with the given status.
func IsStatus(err error, status int) bool {
	var e *Error
	return errors.As(err, &e) && e.StatusCode == status
}

func backoff(attempt int) time.Duration {
	return time.Duration(1<<attempt) * 700 * time.Millisecond
}
