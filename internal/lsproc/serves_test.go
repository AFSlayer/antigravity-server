package lsproc

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

func portOf(t *testing.T, s *httptest.Server) int {
	t.Helper()
	u, err := url.Parse(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	p, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Up to 2.41 the language server serves the web UI over HTTPS; since 2.42 it serves it over plain HTTP on its one
// port. Each scheme is asked for on its own, and an instance's base URL keeps the one it was found with.
func TestServesWebUIBySchemeAndBaseURL(t *testing.T) {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><script>window.__APP_CONFIG__={}</script></html>`))
	})
	plain := httptest.NewServer(page)
	defer plain.Close()
	tls := httptest.NewTLSServer(page)
	defer tls.Close()

	if !servesWebUI("http", portOf(t, plain)) || servesWebUI("https", portOf(t, plain)) {
		t.Error("a plain HTTP server must answer over http only")
	}
	if !servesWebUI("https", portOf(t, tls)) || servesWebUI("http", portOf(t, tls)) {
		t.Error("an HTTPS server must answer over https only")
	}
	for _, c := range []struct{ scheme, want string }{{"", "https://127.0.0.1:9"}, {"https", "https://127.0.0.1:9"}, {"http", "http://127.0.0.1:9"}} {
		if got := (&Instance{Port: 9, Scheme: c.scheme}).BaseURL(); got != c.want {
			t.Errorf("scheme %q: base URL %q, want %q", c.scheme, got, c.want)
		}
	}
}
