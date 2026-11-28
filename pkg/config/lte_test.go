package config

import (
	"encoding/json"
	"testing"
)

func wifi() *AgentConfig {
	return &AgentConfig{VideoWidth: 640, VideoHeight: 480, VideoFps: 30, H264BitrateBps: 3_000_000,
		WebRTCStartBitrateBps: 800_000, WebRTCMaxBitrateBps: 2_000_000, WebRTCMinBitrateBps: 300_000}
}

func TestWifiUsesStoredSettings(t *testing.T) {
	for _, link := range []string{"", "wifi"} {
		c := wifi()
		c.NetworkLink = link
		e := c.ForLink()
		if e.VideoOutput != nil || e.WebRTCMaxBitrateBps != 2_000_000 || e.H264BitrateBps != 3_000_000 {
			t.Fatalf("%q changed the settings: %+v", link, e)
		}
	}
}

func TestLteDefaultsToLowAndLeavesStoredSettings(t *testing.T) {
	c := wifi()
	c.NetworkLink = "lte"
	e := c.ForLink()
	if o := e.VideoOutput; o == nil || o.Width != 320 || o.Fps != 15 || !o.MuteAudio {
		t.Fatalf("not low: %+v", o)
	}
	if e.WebRTCMaxBitrateBps != 150_000 || e.WebRTCStartBitrateBps != 150_000 || e.WebRTCMinBitrateBps != 150_000 || e.H264BitrateBps != 150_000 {
		t.Fatalf("bitrates: %+v", e)
	}
	if c.WebRTCMaxBitrateBps != 2_000_000 || c.H264BitrateBps != 3_000_000 || c.VideoOutput != nil {
		t.Fatal("stored settings were changed")
	}
}

func TestLteLevels(t *testing.T) {
	custom := &VideoProfile{Width: 480, Height: 360, Fps: 20, BitrateBps: 250_000}
	c := wifi()
	for level, want := range map[string]int{"medium": 400_000, "high": 800_000, "custom": 250_000, "rubbish": 150_000} {
		c.Lte = &LteVideo{Level: level, Custom: custom}
		if got := c.LteProfile().BitrateBps; got != want {
			t.Fatal(level, got)
		}
	}
	c.Lte = &LteVideo{Level: "custom"}
	if c.LteProfile() != LtePresets["low"] || c.ValidateLink() == nil {
		t.Fatal("custom without values")
	}
	c.Lte = &LteVideo{Level: "custom", Custom: &VideoProfile{Width: 320, Height: 240, Fps: 15, BitrateBps: 150}}
	if c.ValidateLink() == nil {
		t.Fatal("accepted a tiny bitrate")
	}
}

func TestOldStoredVideoOutputIsIgnored(t *testing.T) {
	var c AgentConfig
	if err := json.Unmarshal([]byte(`{"videoOutput":{"width":320},"lteQuality":"high"}`), &c); err != nil || c.VideoOutput != nil {
		t.Fatal(err, c.VideoOutput)
	}
}
