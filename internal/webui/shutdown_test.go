package webui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShutdownHandler(t *testing.T) {
	asked := 0
	addon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/shutdown" || r.Header.Get(shutdownHeader) != "shutdown" {
			t.Errorf("unexpected request %s", r.URL.Path)
		}
		asked++
		w.WriteHeader(http.StatusAccepted)
	}))
	defer addon.Close()
	// An add-on without the endpoint redirects to its login page.
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}))
	defer old.Close()

	armed := func() map[string]any { return map[string]any{"armed": true} }
	cases := []struct {
		name, method, header, base string
		health                     HealthProvider
		want                       int
	}{
		{"get", http.MethodGet, "shutdown", addon.URL, nil, http.StatusMethodNotAllowed},
		{"no header", http.MethodPost, "", addon.URL, nil, http.StatusForbidden},
		{"armed", http.MethodPost, "shutdown", addon.URL, armed, http.StatusConflict},
		{"old add-on", http.MethodPost, "shutdown", old.URL, nil, http.StatusBadGateway},
		{"ok", http.MethodPost, "shutdown", addon.URL, nil, http.StatusOK},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/api/shutdown", nil)
		req.Header.Set(shutdownHeader, c.header)
		rec := httptest.NewRecorder()
		shutdownHandler(c.health, c.base)(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
	}
	if asked != 1 {
		t.Errorf("add-on asked %d times, want 1", asked)
	}
}
