// internal/webui/linktest.go
package webui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// The link test itself runs in the optional connectivity service, on the host. This only
// passes the page's requests through, and refuses a full test while the vehicle is armed.

const linkTestHeader = "linktest" // value of shutdownHeader's header name for these requests

var linkTestClient = &http.Client{
	Timeout: 4 * time.Second,
	// An older add-on redirects to its login page; that is not an answer.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func linkTestHandler(health HealthProvider, base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			resp, err := linkTestClient.Get(base + "/api/linktest")
			if err != nil {
				writeJSON(w, map[string]any{"available": false})
				return
			}
			defer resp.Body.Close()
			var out map[string]any
			if resp.StatusCode != http.StatusOK ||
				json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(&out) != nil || out == nil {
				writeJSON(w, map[string]any{"available": false})
				return
			}
			out["available"] = true
			writeJSON(w, out)

		case http.MethodPost:
			// A custom header: another web site cannot add it without permission from this server.
			if r.Header.Get(shutdownHeader) != linkTestHeader {
				http.Error(w, "refused", http.StatusForbidden)
				return
			}
			body, err := io.ReadAll(io.LimitReader(r.Body, 1024))
			var cmd struct {
				Action string `json:"action"`
				Kind   string `json:"kind"`
			}
			if err != nil || json.Unmarshal(body, &cmd) != nil {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			if cmd.Action == "start" && cmd.Kind == "full" && health != nil {
				if armed, _ := health()["armed"].(bool); armed {
					http.Error(w, "The vehicle is armed. Disarm it first.", http.StatusConflict)
					return
				}
			}
			req, err := http.NewRequest(http.MethodPost, base+"/api/linktest", bytes.NewReader(body))
			if err != nil {
				http.Error(w, "bad connectivity address", http.StatusInternalServerError)
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(shutdownHeader, linkTestHeader)
			resp, err := linkTestClient.Do(req)
			if err != nil {
				http.Error(w, "The connectivity add-on is not answering.", http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			var reply struct {
				Error string `json:"error"`
			}
			_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&reply)
			switch {
			case resp.StatusCode == http.StatusAccepted:
				writeJSON(w, map[string]any{"ok": true})
			case reply.Error != "":
				http.Error(w, reply.Error, resp.StatusCode)
			default:
				http.Error(w, "Update the connectivity add-on to use the link test.", http.StatusBadGateway)
			}

		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
