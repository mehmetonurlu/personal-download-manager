package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// App updates: PDM looks at the latest release of its GitHub repository, downloads the
// installer (PDM-Setup.exe) in the background and runs it in update mode when the user
// clicks "Restart and update". Releases must be tagged with the version (v1.2.0 or 1.2.0)
// and carry PDM-Setup.exe as an asset; drafts and pre-releases are ignored by GitHub's
// "latest" endpoint.

const (
	UpdateRepo          = "mehmetonurlu/personal-download-manager"
	UpdateAsset         = "PDM-Setup.exe"
	AppUpdateInterval   = 15 * time.Minute
	appUpdateFirstCheck = 20 * time.Second
)

var (
	// variables so tests can point them at a local server
	updateAPIURL      = "https://api.github.com/repos/" + UpdateRepo + "/releases/latest"
	updateAssetPrefix = "https://github.com/" + UpdateRepo + "/releases/download/"
	updateReleasePage = "https://github.com/" + UpdateRepo + "/releases"
)

// AppUpdateInfo is what the interface shows (event "appUpdate", GET /api/app-update).
type AppUpdateInfo struct {
	Current   string  `json:"current"`
	Latest    string  `json:"latest,omitempty"`
	Available bool    `json:"available"`
	Notes     string  `json:"notes,omitempty"`
	PageURL   string  `json:"pageUrl"`
	Published int64   `json:"published,omitempty"` // ms
	Size      int64   `json:"size,omitempty"`
	HasAsset  bool    `json:"hasAsset"`  // the release carries PDM-Setup.exe
	Checking  bool    `json:"checking"`  // a check is running
	LastCheck int64   `json:"lastCheck"` // ms, last successful check
	Error     string  `json:"error,omitempty"`
	State     string  `json:"state"` // "" | downloading | ready | installing
	Progress  float64 `json:"progress"`
}

type releaseAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"` // "sha256:…" (GitHub adds it to new uploads)
}

type release struct {
	Tag        string         `json:"tag_name"`
	Name       string         `json:"name"`
	Body       string         `json:"body"`
	HTMLURL    string         `json:"html_url"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Published  time.Time      `json:"published_at"`
	Assets     []releaseAsset `json:"assets"`
}

// AppUpdater checks for, downloads and verifies new versions of PDM.
type AppUpdater struct {
	Dir     string                   // where installers are kept (data folder\update)
	OnEvent func(AppUpdateInfo)      // every change (the interface listens)
	OnFound func(info AppUpdateInfo) // a new version is ready to install (once per version)

	mu       sync.Mutex
	info     AppUpdateInfo
	asset    *releaseAsset
	etag     string
	rel      *release
	notified string
	checkMu  sync.Mutex // one check at a time
	dlMu     sync.Mutex // one download at a time
	client   *http.Client
}

func NewAppUpdater(dir string) *AppUpdater {
	u := &AppUpdater{
		Dir:    dir,
		info:   AppUpdateInfo{Current: AppVersion, PageURL: updateReleasePage},
		client: &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}},
	}
	u.cleanOld()
	return u
}

func (u *AppUpdater) Info() AppUpdateInfo {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.info
}

func (u *AppUpdater) emit() {
	if u.OnEvent != nil {
		u.OnEvent(u.Info())
	}
}

func (u *AppUpdater) set(f func(i *AppUpdateInfo)) {
	u.mu.Lock()
	f(&u.info)
	u.mu.Unlock()
	u.emit()
}

// cleanOld deletes installers of this version or older (left over after an update).
func (u *AppUpdater) cleanOld() {
	entries, _ := os.ReadDir(u.Dir)
	for _, e := range entries {
		name := e.Name()
		v := strings.TrimSuffix(strings.TrimPrefix(name, "PDM-Setup-"), ".exe")
		if strings.HasSuffix(name, ".part") || CompareVersions(v, AppVersion) <= 0 {
			os.Remove(filepath.Join(u.Dir, name))
		}
	}
}

// Check asks GitHub for the latest release. With download=true a new version is
// downloaded right away (the automatic checks do that).
func (u *AppUpdater) Check(ctx context.Context, download bool) (AppUpdateInfo, error) {
	u.checkMu.Lock()
	u.set(func(i *AppUpdateInfo) { i.Checking = true })
	rel, err := u.fetch(ctx)
	if err != nil {
		u.set(func(i *AppUpdateInfo) { i.Checking = false; i.Error = err.Error() })
		u.checkMu.Unlock()
		return u.Info(), err
	}
	latest := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(rel.Tag), "v"), "V")
	var asset *releaseAsset
	for k := range rel.Assets {
		a := &rel.Assets[k]
		if strings.EqualFold(a.Name, UpdateAsset) && strings.HasPrefix(a.URL, updateAssetPrefix) && a.Size > 0 {
			asset = a
			break
		}
	}
	newer := CompareVersions(latest, AppVersion) > 0
	u.mu.Lock()
	changed := u.info.Latest != latest
	u.asset = asset
	u.info.Checking = false
	u.info.Error = ""
	u.info.LastCheck = nowMs()
	u.info.Latest = latest
	u.info.Available = newer
	u.info.HasAsset = asset != nil
	u.info.Notes = strings.TrimSpace(rel.Body)
	if len(u.info.Notes) > 6000 {
		u.info.Notes = u.info.Notes[:6000] + "…"
	}
	if strings.HasPrefix(rel.HTMLURL, "https://github.com/"+UpdateRepo+"/") {
		u.info.PageURL = rel.HTMLURL
	}
	u.info.Published = 0
	if !rel.Published.IsZero() {
		u.info.Published = rel.Published.UnixMilli()
	}
	u.info.Size = 0
	if asset != nil {
		u.info.Size = asset.Size
	}
	if changed && u.info.State != "installing" {
		u.info.State, u.info.Progress = "", 0
	}
	u.mu.Unlock()
	u.checkMu.Unlock()

	if newer && asset != nil {
		// already downloaded earlier (e.g. before a restart)?
		if p := u.installerPath(latest); u.verify(p, asset) == nil {
			u.set(func(i *AppUpdateInfo) { i.State, i.Progress = "ready", 100 })
			u.found()
		} else if download {
			go func() { _, _ = u.Download() }()
		}
	}
	u.emit()
	return u.Info(), nil
}

func (u *AppUpdater) fetch(ctx context.Context) (*release, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", updateAPIURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "PDM/"+AppVersion)
	u.mu.Lock()
	if u.etag != "" && u.rel != nil {
		// an unchanged answer (304) does not count against GitHub's hourly limit
		req.Header.Set("If-None-Match", u.etag)
	}
	u.mu.Unlock()
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach GitHub. Check your internet connection.")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotModified:
		u.mu.Lock()
		defer u.mu.Unlock()
		if u.rel != nil {
			return u.rel, nil
		}
		return nil, errors.New("GitHub sent an empty answer")
	case resp.StatusCode == http.StatusNotFound:
		return nil, errors.New("No release has been published yet.")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, errors.New("GitHub is limiting requests right now. Try again in a while.")
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("GitHub answered HTTP %d", resp.StatusCode)
	}
	var rel release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return nil, errors.New("GitHub's answer could not be read")
	}
	if rel.Tag == "" || rel.Draft || rel.Prerelease {
		return nil, errors.New("No release has been published yet.")
	}
	u.mu.Lock()
	u.etag = resp.Header.Get("ETag")
	u.rel = &rel
	u.mu.Unlock()
	return &rel, nil
}

func (u *AppUpdater) installerPath(version string) string {
	return filepath.Join(u.Dir, "PDM-Setup-"+SanitizeFileName(version)+".exe")
}

// verify checks a downloaded installer: size, SHA-256 (when GitHub gives one) and that it
// is a Windows program.
func (u *AppUpdater) verify(p string, a *releaseAsset) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if st.Size() != a.Size {
		return fmt.Errorf("the file is %d bytes instead of %d", st.Size(), a.Size)
	}
	head := make([]byte, 2)
	if _, err := io.ReadFull(f, head); err != nil || !bytes.Equal(head, []byte("MZ")) {
		return errors.New("the file is not a Windows program")
	}
	if want, ok := strings.CutPrefix(strings.ToLower(a.Digest), "sha256:"); ok && want != "" {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) != want {
			return errors.New("the file's checksum does not match the release")
		}
	}
	return nil
}

// Download fetches the installer of the latest version and checks it.
// Returns the installer's path.
func (u *AppUpdater) Download() (string, error) {
	u.dlMu.Lock()
	defer u.dlMu.Unlock()
	u.mu.Lock()
	a, ver, avail, state := u.asset, u.info.Latest, u.info.Available, u.info.State
	u.mu.Unlock()
	if !avail || a == nil {
		return "", errors.New("There is no update to download.")
	}
	p := u.installerPath(ver)
	if state == "ready" && u.verify(p, a) == nil {
		return p, nil
	}
	if !strings.HasPrefix(a.URL, updateAssetPrefix) {
		return "", errors.New("invalid download address")
	}
	if err := os.MkdirAll(u.Dir, 0o755); err != nil {
		return "", err
	}
	u.set(func(i *AppUpdateInfo) { i.State, i.Progress, i.Error = "downloading", 0, "" })
	tmp := p + ".part"
	last := time.Now()
	err := httpDownload(a.URL, tmp, func(done, total int64) {
		if time.Since(last) < 300*time.Millisecond {
			return
		}
		last = time.Now()
		if total <= 0 {
			total = a.Size
		}
		u.set(func(i *AppUpdateInfo) { i.Progress = float64(done) * 100 / float64(total) })
	})
	if err == nil {
		if err = u.verify(tmp, a); err == nil {
			os.Remove(p)
			err = os.Rename(tmp, p)
		}
	}
	if err != nil {
		os.Remove(tmp)
		u.set(func(i *AppUpdateInfo) {
			i.State, i.Progress, i.Error = "", 0, "The update could not be downloaded: "+err.Error()
		})
		return "", err
	}
	u.set(func(i *AppUpdateInfo) { i.State, i.Progress = "ready", 100 })
	u.found()
	return p, nil
}

// found calls OnFound once per version.
func (u *AppUpdater) found() {
	u.mu.Lock()
	info := u.info
	first := u.notified != info.Latest
	u.notified = info.Latest
	u.mu.Unlock()
	if first && u.OnFound != nil {
		u.OnFound(info)
	}
}

// Prepare makes sure the installer is downloaded and returns its path (for "Update now").
func (u *AppUpdater) Prepare() (string, error) {
	u.mu.Lock()
	installing := u.info.State == "installing"
	u.mu.Unlock()
	if installing {
		return "", errors.New("The update is already being installed.")
	}
	return u.Download()
}

// SetInstalling marks the update as being installed (the app is about to close).
func (u *AppUpdater) SetInstalling(on bool) {
	u.set(func(i *AppUpdateInfo) {
		if on {
			i.State = "installing"
		} else if i.State == "installing" {
			i.State = "ready"
		}
	})
}

// Loop checks right after the start and then every AppUpdateInterval while enabled()
// is true. A new version is downloaded in the background.
func (u *AppUpdater) Loop(enabled func() bool) {
	time.Sleep(appUpdateFirstCheck)
	for {
		if enabled() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, _ = u.Check(ctx, true)
			cancel()
		}
		time.Sleep(AppUpdateInterval)
	}
}

// CompareVersions compares dotted versions ("1.10.0" > "1.9.2"). A suffix such as
// "-beta" makes a version older than the same version without it.
func CompareVersions(a, b string) int {
	pa, sa := splitVersion(a)
	pb, sb := splitVersion(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	switch {
	case sa == sb:
		return 0
	case sa == "":
		return 1
	case sb == "":
		return -1
	case sa < sb:
		return -1
	}
	return 1
}

func splitVersion(v string) ([]int, string) {
	v = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
	suffix := ""
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v, suffix = v[:i], v[i+1:]
	}
	var nums []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			n = -1 // not a number: older than anything real
		}
		nums = append(nums, n)
	}
	return nums, suffix
}
