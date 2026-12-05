//go:build !windows

package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fake yt-dlp for the 1.0.7 fixes:
//   - no file name given (-o "%(title)...") and the folder has Video.mp4: "already downloaded"
//   - "fail" in the URL: error; "slow" in the URL: runs for a while
const fakeYtdlpFix = `#!/bin/sh
dir=""; out=""; url=""; prev=""
for a in "$@"; do
  [ "$prev" = "-P" ] && dir="$a"
  [ "$prev" = "-o" ] && out="$a"
  prev="$a"; url="$a"
done
case "$url" in *fail*) sleep 0.5; echo "ERROR: HTTP Error 403: Forbidden"; exit 1;; esac
case "$url" in *slow*) echo "HZ|downloading|10|1000|NA|100|5|NA|NA"; sleep 6;; esac
case "$out" in
  "%(title)"*) if [ -f "$dir/Video.mp4" ]; then echo "[download] $dir/Video.mp4 has already been downloaded"; exit 0; fi;;
esac
name=$(echo "$out" | sed 's/\.%(ext)s$//')
: > "$dir/$name.mp4"
echo "HZ|finished|1000|1000|NA|NA|NA|NA|NA"
echo "HZFILE|$dir/$name.mp4"
exit 0
`

func newFixManager(t *testing.T) (*Manager, string) {
	dir := t.TempDir()
	tools := filepath.Join(dir, "tools")
	os.MkdirAll(tools, 0o755)
	if err := os.WriteFile(filepath.Join(tools, "yt-dlp"), []byte(fakeYtdlpFix), 0o755); err != nil {
		t.Fatal(err)
	}
	dl := filepath.Join(dir, "dl")
	return NewManager(filepath.Join(dir, "data"), Tools{Dir: tools}, dl, &fakePlatform{}), dl
}

func countdownOn(m *Manager) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.powerTimer != nil
}

func TestSameNameVideoGetsOwnFile(t *testing.T) {
	m, dl := newFixManager(t)
	os.MkdirAll(dl, 0o755)
	os.WriteFile(filepath.Join(dl, "Video.mp4"), []byte("another video"), 0o644)
	d, err := m.Add(AddRequest{URL: "https://example.com/v", Kind: "media"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "completion", func() bool { return status(m, d.ID).Status == StCompleted })
	x := status(m, d.ID)
	if x.FileName != "Video (1)" || filepath.Base(x.FilePath) != "Video (1).mp4" {
		t.Fatalf("want its own file \"Video (1).mp4\", got name %q path %q", x.FileName, x.FilePath)
	}
	if b, _ := os.ReadFile(filepath.Join(dl, "Video.mp4")); string(b) != "another video" {
		t.Fatal("the other video must stay untouched")
	}
}

func TestFreeMediaName(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"Klip.mp4", "Klip (1).mkv", "klip (2).f137.mp4"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	if got := freeMediaName(filepath.Join(dir, "Klip (1).mkv")); got != "Klip (3)" {
		t.Fatalf("got %q", got)
	}
}

func TestCountdownStartsWhenLastDownloadFails(t *testing.T) {
	m, _ := newFixManager(t)
	m.SetAfterDone("shutdown")
	ok, _ := m.Add(AddRequest{URL: "https://example.com/ok", Kind: "media"})
	bad, _ := m.Add(AddRequest{URL: "https://example.com/fail", Kind: "media"})
	waitFor(t, "both ended", func() bool {
		return status(m, ok.ID).Status == StCompleted && status(m, bad.ID).Status == StError
	})
	waitFor(t, "countdown", func() bool { return countdownOn(m) })
	m.CancelPower()
}

func TestCountdownStopsForNewDownloadAndComesBack(t *testing.T) {
	m, _ := newFixManager(t)
	m.SetAfterDone("shutdown")
	a, _ := m.Add(AddRequest{URL: "https://example.com/a", Kind: "media"})
	waitFor(t, "a done", func() bool { return status(m, a.ID).Status == StCompleted })
	waitFor(t, "countdown", func() bool { return countdownOn(m) })
	b, _ := m.Add(AddRequest{URL: "https://example.com/b-slow", Kind: "media"})
	waitFor(t, "countdown cancelled by the new download", func() bool { return !countdownOn(m) })
	waitFor(t, "b done", func() bool { return status(m, b.ID).Status == StCompleted })
	waitFor(t, "countdown again", func() bool { return countdownOn(m) })
	m.CancelPower()
}

func TestCountdownRechecksBeforeShutdown(t *testing.T) {
	old := powerCountdown
	powerCountdown = 300 * time.Millisecond
	defer func() { powerCountdown = old }()
	m, _ := newFixManager(t)
	fp := m.platform.(*fakePlatform)
	m.SetAfterDone("shutdown")
	a, _ := m.Add(AddRequest{URL: "https://example.com/a", Kind: "media"})
	waitFor(t, "countdown", func() bool { return countdownOn(m) && status(m, a.ID).Status == StCompleted })
	// a download waits in the queue (not started, so nothing cancelled the countdown)
	m.mu.Lock()
	m.hold++
	m.mu.Unlock()
	m.Add(AddRequest{URL: "https://example.com/q", Kind: "media"})
	time.Sleep(600 * time.Millisecond)
	fp.mu.Lock()
	n := len(fp.power)
	fp.mu.Unlock()
	if n != 0 {
		t.Fatal("must not shut down while a download is still waiting")
	}
}

func TestSchedulerOffDoesNotStopScheduledDownloads(t *testing.T) {
	m, _ := newFixManager(t)
	d, _ := m.Add(AddRequest{URL: "https://example.com/s-slow", Kind: "media"})
	m.Action([]string{d.ID}, "schedule") // scheduler is off: keeps running
	waitFor(t, "running", func() bool { return status(m, d.ID).Status == StDownloading })
	time.Sleep(300 * time.Millisecond)
	if x := status(m, d.ID); x.Status != StDownloading || x.Sessions != 1 {
		t.Fatalf("should keep running untouched, got %s (sessions %d)", x.Status, x.Sessions)
	}
	// switching the scheduler on with a closed window pauses it right away
	s := m.Settings()
	s.SchedEnabled = true
	s.SchedStart = time.Now().Add(2 * time.Hour).Format("15:04")
	s.SchedStop = time.Now().Add(3 * time.Hour).Format("15:04")
	m.UpdateSettings(s)
	waitFor(t, "waiting for the window", func() bool { x := status(m, d.ID); return x.Status == StQueued && m.ActiveCount() == 0 })
}

func TestQualityIsValidated(t *testing.T) {
	m, _ := newFixManager(t)
	m.mu.Lock()
	m.hold++
	m.mu.Unlock()
	d, _ := m.Add(AddRequest{URL: "https://example.com/x", Kind: "media", Quality: `<img src=x onerror=alert(1)>`})
	if d.Quality != m.Settings().DefaultQuality {
		t.Fatalf("bad quality kept: %q", d.Quality)
	}
	for q, want := range map[string]bool{"best": true, "1080": true, "2160": true, "01080": false, "abc": false, "": false, "99999": false} {
		if validQuality(q) != want {
			t.Errorf("validQuality(%q) != %v", q, want)
		}
	}
}

func TestWatchEndsAndPausedTorrentPausesAgain(t *testing.T) {
	m, _ := newFixManager(t)
	m.mu.Lock()
	m.downloads["t1"] = &Download{ID: "t1", Kind: "torrent", Status: StQueued, Stream: true, PlayStarted: true}
	m.mu.Unlock()
	m.playBegin("t1")
	m.StopWatching("t1") // player closed, but its stream is still open
	time.Sleep(watchGrace + 300*time.Millisecond)
	if x := status(m, "t1"); !x.Stream {
		t.Fatal("must wait while a stream is open")
	}
	m.playEnd("t1")
	waitFor(t, "watch ended", func() bool { x := status(m, "t1"); return !x.Stream && x.Status == StPaused && !x.PlayStarted })
}
