package webui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConnectivityHint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/lte-hint" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"egress":"LTE","mode":"auto","recommended_video_kbps":2617}`))
	}))
	defer srv.Close()

	got := ConnectivityHint(srv.URL)
	if got["available"] != true || got["egress"] != "LTE" || got["recommended_video_kbps"] != float64(2617) {
		t.Fatalf("unexpected hint: %v", got)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer bad.Close()
	if ConnectivityHint(bad.URL)["available"] != false {
		t.Fatal("expected available=false on HTTP error")
	}
	if ConnectivityHint("http://127.0.0.1:1")["available"] != false {
		t.Fatal("expected available=false when nothing is listening")
	}
}

func TestConnectivityURLDefault(t *testing.T) {
	t.Setenv("MAVSPHERE_CONN_URL", "")
	if connectivityURL() != "http://127.0.0.1:8091" {
		t.Fatal("wrong default")
	}
	t.Setenv("MAVSPHERE_CONN_URL", "http://example:9/")
	if connectivityURL() != "http://example:9" {
		t.Fatal("env override not applied")
	}
}
