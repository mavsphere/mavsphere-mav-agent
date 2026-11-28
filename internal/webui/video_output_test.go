package webui

import (
	"testing"

	"github.com/mavsphere/mavsphere-agent-go/pkg/config"
)

func TestKeepLinkSettings(t *testing.T) {
	current := &config.AgentConfig{Lte: &config.LteVideo{Level: "high"}, NetworkLink: "lte"}

	silent := &config.AgentConfig{}
	keepLinkSettings(silent, current)
	if silent.Lte == nil || silent.Lte.Level != "high" || silent.NetworkLink != "lte" {
		t.Fatal("settings were dropped")
	}

	changing := &config.AgentConfig{Lte: &config.LteVideo{Level: "low"}, NetworkLink: "wifi"}
	keepLinkSettings(changing, current)
	if changing.Lte.Level != "low" || changing.NetworkLink != "wifi" {
		t.Fatal("new values must replace the stored ones")
	}
}
