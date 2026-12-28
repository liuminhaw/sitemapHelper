package sitemapHelper

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDepthLimitMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<a href="/a">A</a><a href="/b">B</a>`)
		case "/a", "/b":
			fmt.Fprint(w, `<a href="/a">A</a><a href="/b">B</a><a href="/">Home</a>`)
		}
	}))
	defer server.Close()

	var logs bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)

	if got := len(Generate(server.URL+"/", 0, false).Urls); got != 1 {
		t.Errorf("depth 0 returned %d URLs, want 1", got)
	}
	if strings.Count(logs.String(), "depth limit 0 with 2 unvisited URLs") != 1 {
		t.Errorf("expected one depth warning, got %q", logs.String())
	}

	// Links between pages on the last level do not require another visit.
	logs.Reset()
	if got := len(Generate(server.URL+"/", 1, false).Urls); got != 3 {
		t.Errorf("depth 1 returned %d URLs, want 3", got)
	}
	if logs.Len() != 0 {
		t.Errorf("unexpected warning for a complete sitemap: %s", logs.String())
	}
}
