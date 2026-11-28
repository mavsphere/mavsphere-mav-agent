package stream

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	cfg "github.com/mavsphere/mavsphere-agent-go/pkg/config"
)

// fakeGst puts stand-ins for the GStreamer tools on PATH.
func fakeGst(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(dir, "gst-launch-1.0"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gst-inspect-1.0"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func waitRunning(t *testing.T, m *Manager) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !m.IsRunning() {
		if time.Now().After(deadline) {
			t.Fatal("publisher did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s hung", what)
	}
}

func TestStartStopSwitchAndRestartDoNotHang(t *testing.T) {
	fakeGst(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewManager(&cfg.AgentConfig{}, "/dev/null", "", nil)

	start := func(room int64) {
		within(t, "Start", func() {
			if err := m.Start(ctx, room); err != nil {
				t.Error(err)
			}
		})
		waitRunning(t, m)
	}

	start(6)
	within(t, "Stop", m.Stop)
	if m.IsRunning() {
		t.Fatal("still running after Stop")
	}

	start(6) // a start after a stop must work
	start(7) // room switch
	within(t, "ForceRestart", func() { _ = m.ForceRestart(ctx, 7) })
	waitRunning(t, m)
	within(t, "Stop", m.Stop)

	// A stopped supervisor must not launch a further pipeline attempt.
	time.Sleep(6 * time.Second)
	if m.IsRunning() {
		t.Fatal("pipeline came back after Stop")
	}
}
