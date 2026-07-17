package webdav

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPropfindRetriesWithTrailingSlashOn404(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.EscapedPath())
		if r.Method != "PROPFIND" {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		switch r.URL.EscapedPath() {
		case "/disk-root":
			http.NotFound(w, r)
		case "/disk-root/":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<multistatus xmlns="DAV:">
  <response>
    <href>/disk-root/</href>
    <propstat>
      <prop>
        <displayname>disk-root</displayname>
        <resourcetype><collection/></resourcetype>
      </prop>
    </propstat>
  </response>
</multistatus>`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.EscapedPath())
		}
	}))
	defer srv.Close()

	cli := &client{
		baseURL: mustParseURL(t, srv.URL),
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}

	items, err := cli.propfind(context.Background(), "/disk-root", 1)
	if err != nil {
		t.Fatalf("propfind returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(paths))
	}
	if paths[0] != "/disk-root" || paths[1] != "/disk-root/" {
		t.Fatalf("unexpected request paths: %#v", paths)
	}
}

func TestBuildURLPreservesExplicitTrailingSlash(t *testing.T) {
	cli := &client{baseURL: mustParseURL(t, "http://example.com/root")}
	got := cli.buildURL("/folder/")
	want := "http://example.com/root/folder/"
	if got != want {
		t.Fatalf("buildURL mismatch: got %q want %q", got, want)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	return u
}
