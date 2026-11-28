package stream

import (
	"strings"
	"testing"

	cfg "github.com/mavsphere/mavsphere-agent-go/pkg/config"
)

func chain(o *cfg.VideoOutput, codec, enc string) string {
	c := &cfg.AgentConfig{VideoCodec: codec, H264Encoder: enc, H264BitrateBps: 1_500_000, VideoOutput: o}
	return buildVideoChain(c, `"/dev/video0"`, "MJPG", 640, 480, 30, 1)
}

var lte = &cfg.VideoOutput{Width: 320, Height: 240, Fps: 15, BitrateBps: 150_000, KeyframeMs: 2000, MuteAudio: true}

func TestEmptyVideoOutputChangesNothing(t *testing.T) {
	for _, v := range [][2]string{{"vp8", ""}, {"h264", "x264enc"}, {"h264", "v4l2h264enc"}} {
		if a, b := chain(nil, v[0], v[1]), chain(&cfg.VideoOutput{}, v[0], v[1]); a != b {
			t.Fatalf("%v: pipeline changed:\n%s\n%s", v, a, b)
		}
	}
}

func TestVideoOutputScalesEveryEncoder(t *testing.T) {
	const scaled = "width=320,height=240,framerate=15/1,pixel-aspect-ratio=1/1"
	want := map[[2]string]string{
		{"vp8", ""}:             "target-bitrate=150000 end-usage=cbr keyframe-max-dist=30",
		{"h264", "x264enc"}:     "bitrate=150 speed-preset=ultrafast key-int-max=30",
		{"h264", "v4l2h264enc"}: "video_bitrate=150000,repeat_sequence_header=1,video_gop_size=30",
	}
	for v, enc := range want {
		got := chain(lte, v[0], v[1])
		if !strings.Contains(got, scaled) || !strings.Contains(got, enc) {
			t.Fatalf("%v: %s", v, got)
		}
	}
}

func TestOutputShapeKeepsShapeAndNeverEnlarges(t *testing.T) {
	c := &cfg.AgentConfig{VideoOutput: &cfg.VideoOutput{Width: 320, Height: 240, Fps: 15}}
	if w, h, f, _, _ := outputShape(c, 1280, 720, 30, 1); w != 320 || h != 180 || f != 15 {
		t.Fatal(w, h, f)
	}
	if w, h, f, _, changed := outputShape(c, 160, 120, 10, 1); changed || w != 160 || h != 120 || f != 10 {
		t.Fatal(w, h, f, changed)
	}
}

func TestMuteAudio(t *testing.T) {
	if !audioMuted(&cfg.AgentConfig{VideoOutput: lte}) || audioMuted(&cfg.AgentConfig{}) {
		t.Fatal("wrong mute state")
	}
}

func TestPipelineFollowsTheLink(t *testing.T) {
	c := &cfg.AgentConfig{VideoCodec: "vp8", WebRTCStartBitrateBps: 800_000, WebRTCMaxBitrateBps: 2_000_000, WebRTCMinBitrateBps: 300_000}
	m := &Manager{conf: c}
	build := func() string {
		return m.buildPipelineForAttempt(1, videoAttempt{codec: "vp8", w: 640, h: 480, fps: 30, useMJPG: true}, false)
	}
	if got := build(); strings.Contains(got, "width=320") || !strings.Contains(got, "max-bitrate=2000000") {
		t.Fatal(got)
	}
	c.NetworkLink = "lte"
	if got := build(); !strings.Contains(got, "width=320,height=240,framerate=15/1") || !strings.Contains(got, "max-bitrate=150000") {
		t.Fatal(got)
	}
}
