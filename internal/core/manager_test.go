//go:build !windows

package core

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// fakePlatform records what the manager asks of the operating system.
type fakePlatform struct {
	mu    sync.Mutex
	power []string
}

func (f *fakePlatform) PickFolder(string) (string, error)               { return "", nil }
func (f *fakePlatform) OpenPath(string) error                           { return nil }
func (f *fakePlatform) RevealPath(string) error                         { return nil }
func (f *fakePlatform) Browsers() []BrowserInfo                         { return nil }
func (f *fakePlatform) InstallExtension(string, string) (string, error) { return "", nil }
func (f *fakePlatform) ShowWindow()                                     {}
func (f *fakePlatform) Notify(string, string)                           {}
func (f *fakePlatform) SetAutostart(bool) error                         { return nil }
func (f *fakePlatform) OpenInPlayer(string) error                       { return nil }
func (f *fakePlatform) SetTorrentHandler(bool) error                    { return nil }
func (f *fakePlatform) Quit()                                           {}
func (f *fakePlatform) Power(a string) error {
	f.mu.Lock()
	f.power = append(f.power, a)
	f.mu.Unlock()
	return nil
}

// fake yt-dlp: fails once when asked for subtitles, otherwise "downloads" quickly.
const fakeYtdlp = `#!/bin/sh
for a in "$@"; do
  if [ "$a" = "--write-subs" ]; then echo "ERROR: Unable to download video subtitles for 'tr': HTTP Error 429"; exit 1; fi
done
echo "HZSZ|[1000, 200]|[null, null]|NA|NA"
echo "[download] Destination: /tmp/x.f137.mp4"
echo "HZ|downloading|500|1000|NA|100|5|NA|NA"
echo "HZ|finished|1000|1000|NA|NA|NA|NA|NA"
sleep 0.2
exit 0
`

func newTestManager(t *testing.T) (*Manager, *fakePlatform) {
	dir := t.TempDir()
	tools := filepath.Join(dir, "tools")
	os.MkdirAll(tools, 0o755)
	if err := os.WriteFile(filepath.Join(tools, "yt-dlp"), []byte(fakeYtdlp), 0o755); err != nil {
		t.Fatal(err)
	}
	fp := &fakePlatform{}
	m := NewManager(filepath.Join(dir, "data"), Tools{Dir: tools}, filepath.Join(dir, "dl"), fp)
	return m, fp
}

func waitFor(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func status(m *Manager, id string) *Download {
	for _, d := range m.List() {
		if d.ID == id {
			return d
		}
	}
	return nil
}

func TestSubtitleFailureRetriesWithoutSubs(t *testing.T) {
	m, _ := newTestManager(t)
	d, err := m.Add(AddRequest{URL: "https://www.youtube.com/watch?v=x", Kind: "media", Subs: true})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "completion", func() bool { x := status(m, d.ID); return x != nil && x.Status == StCompleted })
	if x := status(m, d.ID); !x.NoSubs {
		t.Fatal("should have retried without subtitles")
	}
}

func TestScheduledWaitsAndAfterDoneCountdown(t *testing.T) {
	m, fp := newTestManager(t)
	now := time.Now()
	s := m.Settings()
	s.SchedEnabled = true
	// a window that is surely closed right now: starts in 2 hours, lasts 1 hour
	s.SchedStart = now.Add(2 * time.Hour).Format("15:04")
	s.SchedStop = now.Add(3 * time.Hour).Format("15:04")
	m.UpdateSettings(s)
	sched, _ := m.Add(AddRequest{URL: "https://example.com/v1", Kind: "media", Scheduled: true})
	time.Sleep(700 * time.Millisecond)
	if x := status(m, sched.ID); x.Status != StQueued || !x.Scheduled {
		t.Fatalf("scheduled download should wait, got %s", x.Status)
	}
	// "Bitince: uyku" + a normal download → countdown starts when it is done
	m.SetAfterDone("sleep")
	// the waiting scheduled one must not block the countdown forever: switch the scheduler off
	s.SchedEnabled = false
	m.UpdateSettings(s)
	waitFor(t, "both done", func() bool {
		a := status(m, sched.ID)
		return a.Status == StCompleted
	})
	m.mu.Lock()
	running := m.powerTimer != nil
	m.mu.Unlock()
	if !running {
		t.Fatal("countdown should be running")
	}
	if !m.CancelPower() {
		t.Fatal("cancel should stop it")
	}
	fp.mu.Lock()
	defer fp.mu.Unlock()
	if len(fp.power) != 0 {
		t.Fatal("power action must not run after cancel")
	}
}

func TestHoldBlocksNewDownloads(t *testing.T) {
	m, _ := newTestManager(t)
	m.mu.Lock()
	m.hold++
	m.mu.Unlock()
	d, _ := m.Add(AddRequest{URL: "https://example.com/v2", Kind: "media"})
	time.Sleep(500 * time.Millisecond)
	if x := status(m, d.ID); x.Status != StQueued {
		t.Fatalf("should wait while a component is replaced, got %s", x.Status)
	}
	m.mu.Lock()
	m.hold--
	m.mu.Unlock()
	m.schedule()
	waitFor(t, "start after hold", func() bool { return status(m, d.ID).Status == StCompleted })
}
