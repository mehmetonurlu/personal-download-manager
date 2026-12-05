package core

import (
	"strings"
	"testing"
	"time"
)

func feed(t *testing.T, d *Download, out string) *progressParser {
	p := &progressParser{}
	for _, l := range strings.FieldsFunc(out, func(r rune) bool { return r == '\n' || r == '\r' }) {
		p.handleLine(d, l)
	}
	return p
}

func TestTwoPhaseYouTube(t *testing.T) {
	d := &Download{Kind: "media", Mode: "video"}
	feed(t, d, `[youtube] abc: Downloading webpage
HZSZ|[100000000, 20000000]|[null, null]|NA|NA
[download] Destination: C:\Users\x\Downloads\Video.f137.mp4
HZ|downloading|50000000|100000000|NA|5000000|10|NA|NA`)
	if d.PhaseIndex != 1 || d.PhaseCount != 2 || d.Phase != "Görüntü indiriliyor" {
		t.Fatalf("phase: %d/%d %q", d.PhaseIndex, d.PhaseCount, d.Phase)
	}
	if d.Total != 120000000 || d.Downloaded != 50000000 {
		t.Fatalf("bytes %d/%d", d.Downloaded, d.Total)
	}
	feed2 := `HZ|finished|100000000|100000000|NA|NA|NA|NA|NA
[download] Destination: C:\Users\x\Downloads\Video.f140.m4a
HZ|downloading|10000000|20000000|NA|2000000|5|NA|NA`
	p := &progressParser{phaseSizes: []int64{100000000, 20000000}, destCount: 1}
	for _, l := range strings.Split(feed2, "\n") {
		p.handleLine(d, l)
	}
	if d.Phase != "Ses indiriliyor" || d.Downloaded != 110000000 {
		t.Fatalf("phase2 %q %d", d.Phase, d.Downloaded)
	}
	if int(d.Progress) != 91 {
		t.Fatalf("progress %.2f", d.Progress)
	}
	p.handleLine(d, `[Merger] Merging formats into "C:\Users\x\Downloads\Video.mp4"`)
	if d.Status != StProcessing || d.FilePath != `C:\Users\x\Downloads\Video.mp4` {
		t.Fatalf("merge %s %s", d.Status, d.FilePath)
	}
	p.handleLine(d, `HZFILE|C:\Users\x\Downloads\Video.mp4`)
	if d.Title != "Video" {
		t.Fatalf("title %q", d.Title)
	}
}

func TestAriaReadout(t *testing.T) {
	d := &Download{Kind: "file"}
	feed(t, d, "[#5de24c 15MiB/60MiB(25%) CN:8 DL:4.5MiB ETA:10s]\r[#5de24c 30MiB/60MiB(50%) CN:8 DL:5MiB]")
	if d.Connections != 8 || d.Downloaded != 30*1024*1024 || d.Total != 60*1024*1024 {
		t.Fatalf("aria %d %d/%d", d.Connections, d.Downloaded, d.Total)
	}
	if d.ETA != 6 {
		t.Fatalf("eta %d", d.ETA)
	}
}

func TestPlaylist(t *testing.T) {
	d := &Download{Kind: "media", Playlist: true}
	feed(t, d, `[download] Downloading item 3 of 4
HZSZ|[]|[]|1000|NA
[download] Destination: x.mp4
HZ|downloading|500|1000|NA|100|5|NA|NA`)
	if d.ItemIndex != 3 || int(d.Progress) != 62 {
		t.Fatalf("playlist %d %.1f", d.ItemIndex, d.Progress)
	}
}

func TestErrors(t *testing.T) {
	d := &Download{}
	feed(t, d, "ERROR: [youtube] abc: Private video. Sign in if you've been granted access")
	if !strings.Contains(d.Error, "gizli") {
		t.Fatal(d.Error)
	}
}

func TestProtocolURL(t *testing.T) {
	r, ok := ParseProtocolURL("hizliindir://add?url=https%3A%2F%2Fyoutu.be%2Fx&title=Deneme")
	if !ok || r.PageURL != "https://youtu.be/x" || r.Title != "Deneme" {
		t.Fatalf("%+v %v", r, ok)
	}
	if _, ok := ParseProtocolURL("hizliindir://open"); ok {
		t.Fatal("open should not be a download")
	}
}

func TestSanitize(t *testing.T) {
	if got := SanitizeFileName(`Karyola: "160x200" | Rehber?.`); got != `Karyola_ _160x200_ _ Rehber_` {
		t.Fatal(got)
	}
}

func TestSizeEstimate(t *testing.T) {
	info := &ytInfo{Duration: 100, Formats: []ytFormat{
		{Vcodec: "avc1", Acodec: "none", Height: 1080, Width: 1920, Tbr: 2000},
		{Vcodec: "none", Acodec: "mp4a", Abr: 128},
	}}
	q, audio := qualityOptions(info)
	if audio != 1600000 || len(q) != 1 || q[0].Size != 25000000+1600000 {
		t.Fatalf("%v %d", q, audio)
	}
}

func TestSubtitlesDoNotBreakPhases(t *testing.T) {
	d := &Download{Kind: "media", Mode: "video", Subs: true}
	feed(t, d, `HZSZ|[100, 20]|[null, null]|NA|NA
[info] Writing video subtitles to: C:\x\Video.tr.vtt
[download] Destination: C:\x\Video.tr.vtt
HZ|downloading|5|10|NA|1|1|NA|NA
[download] Destination: C:\x\Video.f137.mp4
HZ|downloading|50|100|NA|5|10|NA|NA`)
	if d.PhaseIndex != 1 || d.Phase != "Görüntü indiriliyor" {
		t.Fatalf("phase: %d %q", d.PhaseIndex, d.Phase)
	}
	if d.Total != 120 || d.Downloaded != 50 {
		t.Fatalf("bytes %d/%d", d.Downloaded, d.Total)
	}
}

func TestSchedule(t *testing.T) {
	s := Settings{SchedStart: "23:00", SchedStop: "06:00", SchedDays: []int{5}} // Friday nights
	fri := time.Date(2026, 12, 4, 23, 30, 0, 0, time.Local)                     // Friday
	if !InSchedule(s, fri) {
		t.Fatal("friday 23:30 should be inside")
	}
	if !InSchedule(s, fri.Add(5*time.Hour)) { // Saturday 04:30 belongs to Friday's window
		t.Fatal("saturday 04:30 should be inside")
	}
	if InSchedule(s, fri.Add(-24*time.Hour)) {
		t.Fatal("thursday should be outside")
	}
	s = Settings{SchedStart: "02:00", SchedStop: "08:00"}
	if InSchedule(s, time.Date(2026, 12, 1, 8, 0, 0, 0, time.Local)) || !InSchedule(s, time.Date(2026, 12, 1, 2, 0, 0, 0, time.Local)) {
		t.Fatal("window edges")
	}
}

func TestThemeAndLangs(t *testing.T) {
	if a, b := ThemeColors(Settings{Palette: "nope"}); a != "#3b82f6" || b != "#06b6d4" {
		t.Fatal(a, b)
	}
	if a, b := ThemeColors(Settings{Palette: "custom", AccentColor: "#FF0000"}); a != "#ff0000" || b == a {
		t.Fatal(a, b)
	}
	if got := cleanLangs(" TR, en ;xx-yyyyyyyyyy, tr"); got != "tr,en" {
		t.Fatal(got)
	}
}

func TestLooksDownloadable(t *testing.T) {
	yes := []string{"https://www.youtube.com/watch?v=abc", "https://youtu.be/abc", "https://x.com/a/status/1",
		"https://site.com/file.zip", "https://cdn.site.com/a/b/video.mp4?x=1", "https://www.instagram.com/reel/xyz/"}
	no := []string{"https://www.youtube.com/", "https://google.com/search?q=a", "hello", "https://site.com/pic.jpg",
		"https://x.com/home", "http://127.0.0.1:41730/a.zip", "https://youtube.com/watch?v=1 extra"}
	for _, s := range yes {
		if _, ok := LooksDownloadable(s); !ok {
			t.Errorf("should accept %s", s)
		}
	}
	for _, s := range no {
		if _, ok := LooksDownloadable(s); ok {
			t.Errorf("should reject %s", s)
		}
	}
	if got := string(setManifestVersion([]byte(`{"manifest_version": 3, "version": "1.2.0"}`))); !strings.Contains(got, `"version": "`+AppVersion+`"`) {
		t.Fatal(got)
	}
}

func TestSanitizeLong(t *testing.T) {
	long := strings.Repeat("ç", 300) + ".zip"
	if got := SanitizeFileName(long); !strings.HasSuffix(got, ".zip") || len([]rune(got)) != 180 {
		t.Fatalf("%d %q", len([]rune(got)), got[len(got)-8:])
	}
	if got := SanitizeFileName("con.txt"); got != "_con.txt" {
		t.Fatal(got)
	}
	if got := SanitizeFileName(`a<b>:c?.`); got != "a_b__c_" {
		t.Fatal(got)
	}
	if parseAriaSize("1.5MiB") != 1572864 || parseAriaETA("1m5s") != 65 {
		t.Fatal("aria parse")
	}
}
