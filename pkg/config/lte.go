package config

import "fmt"

// LteVideo is the picture wanted on mobile data.
type LteVideo struct {
	Level  string        `json:"level,omitempty"`  // low (also ""), medium, high or custom
	Custom *VideoProfile `json:"custom,omitempty"` // used when Level is custom
}

// VideoProfile is the largest picture to send, and its bitrate.
type VideoProfile struct {
	Width      int `json:"width"`
	Height     int `json:"height"`
	Fps        int `json:"fps"`
	BitrateBps int `json:"bitrateBps"`
}

// LtePresets are the fixed levels. Only low has been tried on a real vehicle.
var LtePresets = map[string]VideoProfile{
	"low":    {Width: 320, Height: 240, Fps: 15, BitrateBps: 150_000},
	"medium": {Width: 320, Height: 240, Fps: 15, BitrateBps: 400_000},
	"high":   {Width: 640, Height: 480, Fps: 30, BitrateBps: 800_000},
}

func (p *VideoProfile) validate() error {
	if p == nil {
		return fmt.Errorf("lte: custom needs width, height, fps and bitrate")
	}
	if p.Width < 160 || p.Width > 1920 || p.Height < 120 || p.Height > 1080 {
		return fmt.Errorf("lte: size must be between 160x120 and 1920x1080")
	}
	if p.Fps < 1 || p.Fps > 30 {
		return fmt.Errorf("lte: fps must be 1..30")
	}
	if p.BitrateBps < 100_000 || p.BitrateBps > 5_000_000 {
		return fmt.Errorf("lte: bitrate must be 100..5000 kbit/s")
	}
	return nil
}

// ValidateLink checks the LTE settings and the reported link. The web UI calls it itself,
// because a save with an unusual capture size skips the other checks.
func (c *AgentConfig) ValidateLink() error {
	switch c.NetworkLink {
	case "", "wifi", "lte":
	default:
		return fmt.Errorf("networkLink must be wifi or lte")
	}
	if c.Lte == nil {
		return nil
	}
	switch c.Lte.Level {
	case "", "low", "medium", "high":
		return nil
	case "custom":
		return c.Lte.Custom.validate()
	}
	return fmt.Errorf("lte: level must be low, medium, high or custom")
}

// LteProfile is the chosen LTE picture. Anything unusable falls back to low.
func (c *AgentConfig) LteProfile() VideoProfile {
	if c.Lte != nil {
		if c.Lte.Level == "custom" && c.Lte.Custom.validate() == nil {
			return *c.Lte.Custom
		}
		if p, ok := LtePresets[c.Lte.Level]; ok {
			return p
		}
	}
	return LtePresets["low"]
}

// ForLink returns the settings to build the video pipeline from. It is a copy: on LTE the
// bitrates are replaced and VideoOutput is set, and the stored settings stay as they are.
func (c *AgentConfig) ForLink() AgentConfig {
	out := *c
	out.VideoOutput = nil
	if c.NetworkLink != "lte" {
		return out
	}
	p := c.LteProfile()
	out.VideoOutput = &VideoOutput{Width: p.Width, Height: p.Height, Fps: p.Fps,
		BitrateBps: p.BitrateBps, KeyframeMs: 2000, MuteAudio: true}
	out.H264BitrateBps = p.BitrateBps
	out.WebRTCMaxBitrateBps = p.BitrateBps
	out.WebRTCStartBitrateBps = min(800_000, p.BitrateBps)
	out.WebRTCMinBitrateBps = min(150_000, p.BitrateBps)
	return out
}
