package core

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Tools struct {
	Dir string
}

func (t Tools) YtDlp() string     { return filepath.Join(t.Dir, "yt-dlp"+exeSuffix) }
func (t Tools) Aria2() string     { return filepath.Join(t.Dir, "aria2c"+exeSuffix) }
func (t Tools) Deno() string      { return filepath.Join(t.Dir, "deno"+exeSuffix) }
func (t Tools) FFmpegDir() string { return filepath.Join(t.Dir, "ffmpeg") }
func (t Tools) FFmpeg() string    { return filepath.Join(t.FFmpegDir(), "ffmpeg"+exeSuffix) }
func (t Tools) FFprobe() string   { return filepath.Join(t.FFmpegDir(), "ffprobe"+exeSuffix) }

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

type ComponentInfo struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Desc      string  `json:"desc"`
	Size      string  `json:"size"`
	Installed bool    `json:"installed"`
	Version   string  `json:"version,omitempty"`
	Busy      bool    `json:"busy"`
	Progress  float64 `json:"progress"`
	Message   string  `json:"message,omitempty"`
	Error     string  `json:"error,omitempty"`
	Latest    string  `json:"latest,omitempty"`
}

type compSpec struct {
	id, name, desc, size string
	winURL, linuxURL     string
	repo                 string // with it, "latest" is resolved to one version, so file and checksum belong together
	sums                 string // checksum list next to winURL
	sha256               string // of winURL, when it always is the same file
	path                 func(Tools) string
	versionArgs          []string
}

var compSpecs = []compSpec{
	{
		id: "ytdlp", name: "yt-dlp", desc: "Video extraction and download engine (1000+ sites)", size: "~23 MB",
		winURL:   "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe",
		linuxURL: "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp",
		repo:     "yt-dlp/yt-dlp", sums: "SHA2-256SUMS",
		path: Tools.YtDlp, versionArgs: []string{"--version"},
	},
	{
		id: "aria2", name: "aria2", desc: "Multi-connection accelerator (fallback for files, used for videos)", size: "~2.5 MB",
		winURL:   "https://github.com/aria2/aria2/releases/download/release-1.37.0/aria2-1.37.0-win-64bit-build1.zip",
		linuxURL: "https://github.com/abcfy2/aria2-static-build/releases/latest/download/aria2-x86_64-linux-musl_static.zip",
		sha256:   "67d015301eef0b612191212d564c5bb0a14b5b9c4796b76454276a4d28d9b288",
		path:     Tools.Aria2, versionArgs: []string{"--version"},
	},
	{
		id: "ffmpeg", name: "FFmpeg", desc: "Merges video + audio, converts to MP3", size: "~90 MB",
		winURL: "https://github.com/yt-dlp/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl-shared.zip",
		sums:   "checksums.sha256",
		path:   Tools.FFmpeg, versionArgs: []string{"-version"},
	},
	{
		id: "deno", name: "Deno", desc: "Needed to unlock every YouTube quality", size: "~43 MB",
		winURL: "https://github.com/denoland/deno/releases/latest/download/deno-x86_64-pc-windows-msvc.zip",
		repo:   "denoland/deno", sums: "deno-x86_64-pc-windows-msvc.zip.sha256sum",
		path: Tools.Deno, versionArgs: []string{"--version"},
	},
}

type Components struct {
	tools   Tools
	mu      sync.Mutex
	state   map[string]*ComponentInfo
	onEvent func([]ComponentInfo)

	// Swap, when set, wraps the moment the new files replace the old ones
	// (the download manager holds new downloads back for that short time).
	Swap func(place func() error) error
}

func NewComponents(t Tools, onEvent func([]ComponentInfo)) *Components {
	c := &Components{tools: t, state: map[string]*ComponentInfo{}, onEvent: onEvent}
	for _, s := range compSpecs {
		c.state[s.id] = &ComponentInfo{ID: s.id, Name: s.name, Desc: s.desc, Size: s.size}
	}
	removeOldCopies(t.Dir, t.FFmpegDir())
	return c
}

func (c *Components) Tools() Tools { return c.tools }

func (c *Components) spec(id string) *compSpec {
	for i := range compSpecs {
		if compSpecs[i].id == id {
			return &compSpecs[i]
		}
	}
	return nil
}

func runVersion(exe string, args []string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := execCommand(ctx, exe, args...)
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return ""
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	f := strings.Fields(line)
	switch {
	case strings.HasPrefix(line, "ffmpeg version") && len(f) >= 3:
		v := f[2]
		if len(v) > 18 {
			v = v[:18]
		}
		return v
	case strings.HasPrefix(line, "aria2 version") && len(f) >= 3:
		return f[2]
	case strings.HasPrefix(line, "deno ") && len(f) >= 2:
		return f[1]
	}
	if len(line) > 30 {
		line = line[:30]
	}
	return line
}

// Refresh re-checks installation status and versions.
func (c *Components) Refresh() {
	for _, s := range compSpecs {
		p := s.path(c.tools)
		inst := fileExists(p)
		ver := ""
		if inst {
			ver = runVersion(p, s.versionArgs)
		}
		c.mu.Lock()
		st := c.state[s.id]
		st.Installed = inst
		st.Version = ver
		c.mu.Unlock()
	}
	c.emit()
}

func (c *Components) List() []ComponentInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]ComponentInfo, 0, len(compSpecs))
	for _, s := range compSpecs {
		out = append(out, *c.state[s.id])
	}
	return out
}

// Name returns the display name of a component.
func (c *Components) Name(id string) string {
	if s := c.spec(id); s != nil {
		return s.name
	}
	return id
}

func (c *Components) Installed(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state[id] != nil && c.state[id].Installed
}

func (c *Components) Missing() []string {
	var ids []string
	for _, s := range compSpecs {
		if !fileExists(s.path(c.tools)) && c.urlFor(&s) != "" {
			ids = append(ids, s.id)
		}
	}
	return ids
}

func (c *Components) emit() {
	if c.onEvent != nil {
		c.onEvent(c.List())
	}
}

func (c *Components) urlFor(s *compSpec) string {
	if runtime.GOOS == "windows" {
		return s.winURL
	}
	return s.linuxURL
}

func (c *Components) setBusy(id string, busy bool, pct float64, msg, errMsg string) {
	c.mu.Lock()
	st := c.state[id]
	st.Busy, st.Progress, st.Message, st.Error = busy, pct, msg, errMsg
	c.mu.Unlock()
	c.emit()
}

// Install downloads (or re-downloads) a component. Safe to call concurrently for different ids.
func (c *Components) Install(id string) error {
	s := c.spec(id)
	if s == nil {
		return errors.New("unknown component")
	}
	c.mu.Lock()
	if c.state[id].Busy {
		c.mu.Unlock()
		return errors.New("already being downloaded")
	}
	c.state[id].Busy = true
	c.mu.Unlock()

	url := c.urlFor(s)
	if url == "" {
		c.setBusy(id, false, 0, "", "Not supported on this system")
		return errors.New("not supported on this system")
	}
	if err := os.MkdirAll(c.tools.Dir, 0o755); err != nil {
		c.setBusy(id, false, 0, "", err.Error())
		return err
	}
	c.setBusy(id, true, 0, "Downloading…", "")
	tmp := filepath.Join(c.tools.Dir, id+".download")
	last := time.Now()
	progress := func(done, total int64) {
		if time.Since(last) < 250*time.Millisecond {
			return
		}
		last = time.Now()
		pct := 0.0
		if total > 0 {
			pct = float64(done) * 100 / float64(total)
		}
		c.setBusy(id, true, pct, fmt.Sprintf("Downloading… %s / %s", HumanBytes(done), HumanBytes(total)), "")
	}
	err := s.fetch(url, tmp, progress)
	if errors.Is(err, errChecksum) {
		// a new version may have been published between the two requests: once more
		err = s.fetch(url, tmp, progress)
	}
	if err != nil {
		os.Remove(tmp)
		c.setBusy(id, false, 0, "", "Download failed: "+err.Error())
		return err
	}
	c.setBusy(id, true, 100, "Installing…", "")
	if c.Swap != nil {
		err = c.Swap(func() error { return c.place(s, tmp) })
	} else {
		err = c.place(s, tmp)
	}
	os.Remove(tmp)
	if err != nil {
		c.setBusy(id, false, 0, "", "Install failed: "+err.Error())
		return err
	}
	ver := runVersion(s.path(c.tools), s.versionArgs)
	c.mu.Lock()
	st := c.state[id]
	st.Busy, st.Progress, st.Message, st.Error = false, 100, "", ""
	st.Installed, st.Version = true, ver
	c.mu.Unlock()
	c.emit()
	return nil
}

// replaceFile moves src over dst even if dst is a running executable (Windows allows renaming
// it): programs already running keep using the old copy, new ones start the new one.
func replaceFile(src, dst string) error {
	if fileExists(dst) {
		old := dst + ".old"
		if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
			// an even older copy is still running: park this one under another name
			old = fmt.Sprintf("%s.%d.old", dst, time.Now().UnixNano())
		}
		if err := os.Rename(dst, old); err != nil {
			return err
		}
		if err := os.Rename(src, dst); err != nil {
			_ = os.Rename(old, dst) // put the working copy back
			return err
		}
		os.Remove(old) // fails while the old copy still runs; removed on the next start
		return os.Chmod(dst, 0o755)
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	return os.Chmod(dst, 0o755)
}

// removeOldCopies deletes copies left behind by updates (they were still running then).
func removeOldCopies(dirs ...string) {
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && (strings.HasSuffix(e.Name(), ".old") || strings.HasSuffix(e.Name(), ".new") || strings.HasSuffix(e.Name(), ".download")) {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
}

func (c *Components) place(s *compSpec, tmp string) error {
	switch s.id {
	case "ytdlp":
		return replaceFile(tmp, s.path(c.tools))
	case "aria2":
		return extractOne(tmp, "aria2c"+exeSuffix, s.path(c.tools))
	case "deno":
		return extractOne(tmp, "deno"+exeSuffix, s.path(c.tools))
	case "ffmpeg":
		return extractFFmpeg(tmp, c.tools.FFmpegDir())
	}
	return errors.New("unknown component")
}

func extractOne(zipPath, name, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if strings.EqualFold(path.Base(f.Name), name) && !f.FileInfo().IsDir() {
			tmp := dst + ".new"
			if err := writeZipEntry(f, tmp); err != nil {
				return err
			}
			return replaceFile(tmp, dst)
		}
	}
	return fmt.Errorf("%s not found in the archive", name)
}

func extractFFmpeg(zipPath, dstDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	n := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !strings.Contains(f.Name, "/bin/") {
			continue
		}
		base := path.Base(f.Name)
		if strings.EqualFold(base, "ffplay.exe") {
			continue
		}
		tmp := filepath.Join(dstDir, base+".new")
		if err := writeZipEntry(f, tmp); err != nil {
			return err
		}
		if err := replaceFile(tmp, filepath.Join(dstDir, base)); err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("ffmpeg not found in the archive")
	}
	return nil
}

func writeZipEntry(f *zip.File, dst string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

var errChecksum = errors.New("the checksum of the downloaded file does not match; it was not installed")

// fetch downloads the component and compares it with the checksum its authors publish.
// These are programs PDM will run, so without a matching checksum nothing is installed.
func (s *compSpec) fetch(from, dst string, progress func(done, total int64)) error {
	if s.repo != "" {
		tag, err := latestTag(s.repo)
		if err != nil {
			return err
		}
		from = strings.Replace(from, "/releases/latest/download/", "/releases/download/"+tag+"/", 1)
	}
	want := ""
	if runtime.GOOS == "windows" {
		want = s.sha256
	}
	if s.sums != "" {
		i := strings.LastIndex(from, "/")
		list, err := fetchSmall(from[:i+1] + s.sums)
		if err != nil {
			return fmt.Errorf("the checksum could not be read: %w", err)
		}
		if want = findChecksum(list, from[i+1:]); want == "" {
			return errors.New("the checksum of the file was not found")
		}
	}
	if err := httpDownload(from, dst, progress); err != nil {
		return err
	}
	if want == "" {
		return nil // only developer builds on Linux get here
	}
	got, err := fileSHA256(dst)
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, want) {
		return errChecksum
	}
	return nil
}

func fetchSmall(u string) (string, error) {
	resp, err := httpClient.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), err
}

var sha256Re = regexp.MustCompile(`\b[0-9a-fA-F]{64}\b`)

// findChecksum finds the SHA-256 of name in a "<hash>  <name>" list. A list with a single hash
// (Deno: PowerShell's Get-FileHash output) is about that one file.
func findChecksum(list, name string) string {
	for _, l := range strings.Split(list, "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && sha256Re.MatchString(f[0]) {
			return f[0]
		}
	}
	if all := sha256Re.FindAllString(list, -1); len(all) == 1 {
		return all[0]
	}
	return ""
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

var httpClient = &http.Client{
	Timeout:   45 * time.Minute,
	Transport: plainTransport,
}

func httpDownload(url, dst string, progress func(done, total int64)) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "PDM/"+AppVersion)
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	total := resp.ContentLength
	var done int64
	buf := make([]byte, 256*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				out.Close()
				return werr
			}
			done += int64(n)
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	return out.Close()
}

// LatestYtdlpVersion reads the tag name GitHub redirects "latest" to.
func LatestYtdlpVersion() (string, error) { return latestTag("yt-dlp/yt-dlp") }

func latestTag(repo string) (string, error) {
	cl := &http.Client{Timeout: 15 * time.Second, Transport: plainTransport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := cl.Get("https://github.com/" + repo + "/releases/latest")
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	if i := strings.LastIndex(loc, "/tag/"); i >= 0 {
		return loc[i+5:], nil
	}
	return "", errors.New("version not found")
}

func HumanBytes(n int64) string {
	if n <= 0 {
		return "?"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i <= 1 {
		return fmt.Sprintf("%.0f %s", f, units[i])
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}
