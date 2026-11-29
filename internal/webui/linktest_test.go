package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLinkTestProxy(t *testing.T) {
	var got string
	addon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"running":false}`))
			return
		}
		if r.Header.Get(shutdownHeader) != linkTestHeader {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		if strings.Contains(got, "busy") {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"LTE is busy sending."}`))
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer addon.Close()
	old := httptest.NewServer(http.RedirectHandler("/login", http.StatusSeeOther))
	defer old.Close()

	armed := func() map[string]any { return map[string]any{"armed": true} }
	full := `{"action":"start","kind":"full"}`
	cases := []struct {
		name, method, header, base, body string
		health                           HealthProvider
		code                             int
		want                             string
	}{
		{"status", "GET", "", addon.URL, "", nil, 200, `"available": true`},
		{"status old add-on", "GET", "", old.URL, "", nil, 200, `"available": false`},
		{"no header", "POST", "", addon.URL, full, nil, 403, ""},
		{"armed full", "POST", linkTestHeader, addon.URL, full, armed, 409, "armed"},
		{"armed quick", "POST", linkTestHeader, addon.URL, `{"action":"start","kind":"quick"}`, armed, 200, "ok"},
		{"refused by add-on", "POST", linkTestHeader, addon.URL, `{"action":"start","kind":"quick","label":"busy"}`, nil, 409, "busy sending"},
		{"old add-on", "POST", linkTestHeader, old.URL, full, nil, 502, "Update"},
		{"ok", "POST", linkTestHeader, addon.URL, `{"action":"cake","kbit":180}`, nil, 200, "ok"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/api/linktest", strings.NewReader(c.body))
		req.Header.Set(shutdownHeader, c.header)
		rec := httptest.NewRecorder()
		linkTestHandler(c.health, c.base)(rec, req)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s: got %d %q", c.name, rec.Code, rec.Body.String())
		}
	}
	if got != `{"action":"cake","kbit":180}` {
		t.Errorf("body not passed through: %q", got)
	}
}
