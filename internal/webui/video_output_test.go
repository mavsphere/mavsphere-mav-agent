package webui

import (
	"testing"

	"github.com/mavsphere/mavsphere-agent-go/pkg/config"
)

func TestKeepVideoOutput(t *testing.T) {
	current := &config.AgentConfig{VideoOutput: &config.VideoOutput{Fps: 15}}

	fromSettingsPage := &config.AgentConfig{}
	keepVideoOutput(fromSettingsPage, current)
	if fromSettingsPage.VideoOutput == nil || fromSettingsPage.VideoOutput.Fps != 15 {
		t.Fatal("videoOutput was dropped")
	}

	clearing := &config.AgentConfig{VideoOutput: &config.VideoOutput{}}
	keepVideoOutput(clearing, current)
	if clearing.VideoOutput.Fps != 0 {
		t.Fatal("an empty videoOutput must clear it")
	}
}
