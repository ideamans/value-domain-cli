package vdapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ideamans/value-domain-cli/internal/config"
)

func newTest(t *testing.T, h http.HandlerFunc) (*Client, *int32) {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&n, 1)
		if r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			fmt.Fprint(w, `{"errors":{"code":401,"message":"Authorization error."}}`)
			return
		}
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	c := New(&config.Credentials{APIKey: "k", APIBase: srv.URL})
	c.SetRetries(2)
	return c, &n
}

func TestErrorEnvelopeObjectAndArray(t *testing.T) {
	c, _ := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		if strings.HasPrefix(r.URL.Path, "/domainsearch") {
			fmt.Fprint(w, `{"errors":[{"code":400,"message":"a"},{"code":400,"message":"b"}],"request_id":"R1"}`)
			return
		}
		fmt.Fprint(w, `{"errors":{"code":400,"message":"domainname is invalid."},"request_id":"R2"}`)
	})
	_, err := c.Get(context.Background(), "/domains/x/dns", nil)
	if err == nil || !strings.Contains(err.Error(), "domainname is invalid.") || !strings.Contains(err.Error(), "R2") {
		t.Errorf("object envelope: %v", err)
	}
	_, err = c.Get(context.Background(), "/domainsearch", nil)
	if err == nil || !strings.Contains(err.Error(), "a; b") {
		t.Errorf("array envelope: %v", err)
	}
}

func TestNoRetryOn500(t *testing.T) {
	c, n := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		fmt.Fprint(w, `{"errors":{"code":500,"message":"Error 1 has occurred. <br> <br>"}}`)
	})
	_, err := c.Get(context.Background(), "/domains/expired.jp", nil)
	if err == nil || atomic.LoadInt32(n) != 1 {
		t.Fatalf("500 must not be retried: calls=%d err=%v", *n, err)
	}
	if strings.Contains(err.Error(), "<br>") {
		t.Errorf("html left in message: %v", err)
	}
}

func TestWritesAreNotRetriedOn503(t *testing.T) {
	c, n := newTest(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) })
	_, err := c.Do(context.Background(), Request{Method: "PUT", Path: "/domains/x/expiration", Body: map[string]int{"years": 1}})
	if err == nil || atomic.LoadInt32(n) != 1 {
		t.Fatalf("a PUT must be sent once: calls=%d", *n)
	}
}

func TestReadsAreRetriedOn503(t *testing.T) {
	var seen int32
	c, _ := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&seen, 1) < 2 {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"results":[],"request_id":"x"}`)
	})
	if _, err := c.Get(context.Background(), "/domains", nil); err != nil || atomic.LoadInt32(&seen) != 2 {
		t.Fatalf("calls=%d err=%v", seen, err)
	}
}

func TestListAllFollowsPagingMax(t *testing.T) {
	c, n := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		if r.URL.Query().Get("limit") != "100" {
			t.Errorf("limit = %s", r.URL.Query().Get("limit"))
		}
		switch page {
		case "1":
			fmt.Fprint(w, `{"paging":{"max":3,"limit":100,"page":1},"results":[{"domainid":1},{"domainid":2}]}`)
		default:
			fmt.Fprint(w, `{"paging":{"max":3,"limit":100,"page":2},"results":[{"domainid":3}]}`)
		}
	})
	items, paging, err := c.List(context.Background(), "/domains", nil, ListOptions{All: true})
	if err != nil || len(items) != 3 || paging.Max != 3 || atomic.LoadInt32(n) != 2 {
		t.Fatalf("items=%d paging=%v calls=%d err=%v", len(items), paging, *n, err)
	}
}
