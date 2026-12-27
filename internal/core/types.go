package core

import (
	"net/http"
	"net/url"
	"time"
)

const (
	AppName    = "Personal Download Manager"
	AppID      = "pdm"
	AppVersion = "1.3.0"
	BasePort   = 41730
	PortCount  = 10
)

// Download statuses
const (
	StQueued      = "queued"
	StStarting    = "starting"
	StDownloading = "downloading"
	StProcessing  = "processing"
	StPaused      = "paused"
	StCompleted   = "completed"
	StError       = "error"
)

type Settings struct {
	DownloadDir       string `json:"downloadDir"`
	MaxConcurrent     int    `json:"maxConcurrent"`
	Connections       int    `json:"connections"`
	UseAria2          bool   `json:"useAria2"`  // multi-connection downloading (PDM engine / aria2)
	AutoBoost         bool   `json:"autoBoost"` // add connections while it makes the download faster
	SpeedLimitKB      int    `json:"speedLimitKB"`
	DefaultQuality    string `json:"defaultQuality"` // best | 2160 | 1440 | 1080 | 720 | 480 | 360
	DefaultMode       string `json:"defaultMode"`    // video | audio
	CompatMP4         bool   `json:"compatMP4"`
	CloseToTray       bool   `json:"closeToTray"`
	StartWithWindows  bool   `json:"startWithWindows"`
	QuickExtDownloads bool   `json:"quickExtDownloads"`
	Notify            bool   `json:"notify"`
	Theme             string `json:"theme"` // dark | light
	AutoUpdateYtdlp   bool   `json:"autoUpdateYtdlp"`
	AutoCheckApp      bool   `json:"autoCheckApp"` // look for new PDM versions every 15 minutes
	LastUpdateCheck   int64  `json:"lastUpdateCheck"`
	TrayHintShown     bool   `json:"trayHintShown"`
	SubfolderByType   bool   `json:"subfolderByType"`
	CaptureDownloads  bool   `json:"captureDownloads"`
	CaptureMinKB      int    `json:"captureMinKB"`
	CaptureSkipExts   string `json:"captureSkipExts"`

	Palette        string `json:"palette"`        // blue (default) | purple | green | … | custom
	AccentColor    string `json:"accentColor"`    // #rrggbb, used when Palette is "custom"
	ClipboardWatch bool   `json:"clipboardWatch"` // offer to download links copied to the clipboard
	TorrentHandler bool   `json:"torrentHandler"` // open magnet links and .torrent files with PDM
	SubLangs       string `json:"subLangs"`       // subtitle languages, e.g. "tr,en"

	Language  string `json:"language"`  // auto (the language of Windows) | en | tr
	ProxyMode string `json:"proxyMode"` // system | none | manual
	ProxyURL  string `json:"proxyURL"`  // used when ProxyMode is "manual": http://, https:// or socks5://

	SchedEnabled bool   `json:"schedEnabled"`
	SchedStart   string `json:"schedStart"` // "02:00"
	SchedStop    string `json:"schedStop"`  // "08:00" (may be earlier than start: crosses midnight)
	SchedDays    []int  `json:"schedDays"`  // 0=Sunday … 6=Saturday; empty = every day
}

func DefaultSettings(downloadDir string) Settings {
	return Settings{
		DownloadDir:      downloadDir,
		MaxConcurrent:    3,
		Connections:      8,
		UseAria2:         true,
		AutoBoost:        true,
		DefaultQuality:   "1080",
		DefaultMode:      "video",
		CompatMP4:        true,
		CloseToTray:      true,
		Notify:           true,
		Theme:            "dark",
		AutoUpdateYtdlp:  true,
		AutoCheckApp:     true,
		CaptureDownloads: true,
		CaptureSkipExts:  "jpg jpeg png gif webp svg ico bmp avif",
		Palette:          "blue",
		AccentColor:      "#3b82f6",
		ClipboardWatch:   true,
		TorrentHandler:   true,
		SubLangs:         "en",
		Language:         "auto",
		ProxyMode:        "system",
		SchedStart:       "02:00",
		SchedStop:        "08:00",
	}
}

type Download struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	OrigURL   string  `json:"origUrl,omitempty"` // the link before redirects: tried when URL has expired
	MediaURL  string  `json:"mediaUrl,omitempty"`
	Referer   string  `json:"referer,omitempty"`
	Kind      string  `json:"kind"`    // media | file
	Mode      string  `json:"mode"`    // video | audio
	Quality   string  `json:"quality"` // best | 1080 ...
	Playlist  bool    `json:"playlist"`
	Title     string  `json:"title"`
	Thumbnail string  `json:"thumbnail,omitempty"`
	Site      string  `json:"site,omitempty"`
	Duration  float64 `json:"duration,omitempty"`
	Dir       string  `json:"dir"`
	FileName  string  `json:"fileName,omitempty"` // requested base name (without extension for media)
	FilePath  string  `json:"filePath,omitempty"` // final path once known

	Status      string   `json:"status"`
	Phase       string   `json:"phase,omitempty"`
	PhaseIndex  int      `json:"phaseIndex"`
	PhaseCount  int      `json:"phaseCount"`
	ItemIndex   int      `json:"itemIndex,omitempty"`
	ItemCount   int      `json:"itemCount,omitempty"`
	Downloaded  int64    `json:"downloaded"`
	Total       int64    `json:"total"`
	Speed       float64  `json:"speed"`
	ETA         int      `json:"eta"`
	Progress    float64  `json:"progress"`
	Connections int      `json:"connections"`
	Error       string   `json:"error,omitempty"`
	Log         []string `json:"log,omitempty"`
	AddedAt     int64    `json:"addedAt"`
	CompletedAt int64    `json:"completedAt,omitempty"`
	NoAria      bool     `json:"noAria,omitempty"`
	NoNative    bool     `json:"noNative,omitempty"` // the PDM engine failed once: aria2 / yt-dlp take over
	Category    string   `json:"category"`           // video | audio | other
	TempFiles   []string `json:"tempFiles,omitempty"`
	CookieID    string   `json:"cookieId,omitempty"`
	UserAgent   string   `json:"userAgent,omitempty"`
	Single      bool     `json:"single,omitempty"`    // user turned segmented (multi-connection) download off
	Subs        bool     `json:"subs,omitempty"`      // also download subtitles
	NoSubs      bool     `json:"noSubs,omitempty"`    // subtitles failed once: retried without them
	Scheduled   bool     `json:"scheduled,omitempty"` // waits for the scheduler's time window

	// torrents
	InfoHash  string    `json:"infoHash,omitempty"`
	TorFiles  []int     `json:"torFiles,omitempty"`  // selected file indices
	Files     []TorFile `json:"files,omitempty"`     // the selected files (for the player)
	WatchOnly bool      `json:"watchOnly,omitempty"` // "Just watch": deleted when the player closes
	Stream    bool      `json:"stream,omitempty"`    // fetch pieces in playback order (only while being watched)
	// PlayStarted: the torrent was paused and only started for the player; it pauses again afterwards.
	PlayStarted bool `json:"playStarted,omitempty"`

	// LimitKB is this download's own speed limit: 0 = the general setting, -1 = none, >0 = KB/s.
	LimitKB int `json:"limitKB,omitempty"`

	// RetryAt (ms) is set while a download waits to try again after a lost connection.
	RetryAt  int64 `json:"retryAt,omitempty"`
	retries  int   // tries since the last progress
	lastDone int64 // bytes there were at the last failure
	changes  int   // how often the file "changed on the server" and was started again

	// statistics (shown once the download is complete)
	FirstStartAt int64   `json:"firstStartAt,omitempty"` // ms, first time it started
	ActiveMs     int64   `json:"activeMs,omitempty"`     // time spent downloading (pauses not counted)
	ProcMs       int64   `json:"procMs,omitempty"`       // time spent merging/converting
	PeakSpeed    float64 `json:"peakSpeed,omitempty"`
	AvgSpeed     float64 `json:"avgSpeed,omitempty"` // set on completion
	Sessions     int     `json:"sessions,omitempty"` // how many times it was started (1 = never paused)
	StatBase     int64   `json:"statBase,omitempty"` // bytes that were already there when it first started
}

func nowMs() int64 { return time.Now().UnixMilli() }

// AddRequest is what the UI (or the extension, after confirmation) sends to create a download.
type AddRequest struct {
	URL       string  `json:"url"`
	OrigURL   string  `json:"origUrl"`
	MediaURL  string  `json:"mediaUrl"`
	Referer   string  `json:"referer"`
	Kind      string  `json:"kind"`
	Mode      string  `json:"mode"`
	Quality   string  `json:"quality"`
	Playlist  bool    `json:"playlist"`
	Title     string  `json:"title"`
	Thumbnail string  `json:"thumbnail"`
	Site      string  `json:"site"`
	Duration  float64 `json:"duration"`
	Dir       string  `json:"dir"`
	FileName  string  `json:"fileName"`
	Paused    bool    `json:"paused"`
	Total     int64   `json:"total"`
	CookieID  string  `json:"cookieId"`
	UserAgent string  `json:"userAgent"`
	Segmented *bool   `json:"segmented,omitempty"` // nil = default (off for YouTube, on elsewhere)
	Subs      bool    `json:"subs"`
	Scheduled bool    `json:"scheduled"`

	// torrents (Kind "torrent")
	TorrentID string `json:"torrentId"`
	Files     []int  `json:"files"`
	Watch     string `json:"watch"` // "" (just download) | "watch" (only watch) | "both"
	PlayFile  int    `json:"playFile"`
}

type ExtCookie struct {
	Domain         string  `json:"domain"`
	HostOnly       bool    `json:"hostOnly"`
	Path           string  `json:"path"`
	Secure         bool    `json:"secure"`
	ExpirationDate float64 `json:"expirationDate"`
	Name           string  `json:"name"`
	Value          string  `json:"value"`
}

// ExtRequest arrives from the browser extension or the protocol handler.
type ExtRequest struct {
	PageURL  string      `json:"pageUrl"`
	MediaURL string      `json:"mediaUrl"`
	Title    string      `json:"title"`
	Referer  string      `json:"referer"`
	Browser  string      `json:"browser"`
	Cookies  []ExtCookie `json:"cookies,omitempty"`
	CookieID string      `json:"cookieId,omitempty"`
}

type BrowserInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Installed  bool   `json:"installed"`
	Path       string `json:"path,omitempty"`
	Supported  bool   `json:"supported"`
	Note       string `json:"note,omitempty"`
	LastSeen   int64  `json:"lastSeen,omitempty"`
	ExtPageURL string `json:"extPageUrl,omitempty"`
	Store      bool   `json:"store,omitempty"` // the extension comes from the browser's add-on site, not from PDM's folder
}

// FirefoxAddonURL is the page of PDM's extension on addons.mozilla.org. Firefox only installs
// extensions signed by Mozilla, so there is nothing to install until it is published there.
const FirefoxAddonURL = ""

// MarkFromInternet, when set, marks a finished file as coming from the internet, like browsers
// do: Windows (SmartScreen) and Office then warn before running or editing it.
var MarkFromInternet func(path, hostURL, referrer string) error

// ExtDownload is a browser download the extension offers to take over.
type ExtDownload struct {
	URL       string      `json:"url"`
	OrigURL   string      `json:"origUrl"` // before redirects
	Referer   string      `json:"referer"`
	Filename  string      `json:"filename"`
	Mime      string      `json:"mime"`
	Size      int64       `json:"size"`
	Browser   string      `json:"browser"`
	UserAgent string      `json:"userAgent"`
	Cookies   []ExtCookie `json:"cookies,omitempty"`
}

// Platform abstracts OS specific features (implemented for Windows; stubbed elsewhere).
type Platform interface {
	PickFolder(start string) (string, error)
	OpenPath(p string) error
	RevealPath(p string) error
	Browsers() []BrowserInfo
	// InstallExtension copies the extension and opens the browser's extension page.
	// Returns the folder that must be selected in "Load unpacked".
	InstallExtension(browserID string, extDir string) (string, error)
	ShowWindow()
	Notify(title, msg string)
	SetAutostart(on bool) error
	// OpenInPlayer opens a stream address in an installed video player (VLC, PotPlayer…).
	OpenInPlayer(url string) error
	// SetTorrentHandler makes PDM open magnet links and .torrent files (or stops it).
	SetTorrentHandler(on bool) error
	// Power puts the computer to "sleep" or "shutdown".
	Power(action string) error
	Quit()
}

// AppInstaller is implemented by platforms that can install a downloaded PDM update:
// they start the installer in update mode and close the app.
type AppInstaller interface {
	InstallAppUpdate(setupPath string) error
}

// ExtAutoInstaller is implemented by platforms that can load the unpacked extension into a
// browser by themselves (opening its extensions page and clicking through it). It blocks
// until done; step reports progress.
type ExtAutoInstaller interface {
	AutoInstallExtension(browserID, extDir string, step func(msg string)) error
}

// ExtDragger is implemented by platforms where the user can install the extension by dragging
// it from PDM onto the browser's extensions page.
type ExtDragger interface {
	// PrepareExtensionPage opens the browser's extensions page next to PDM and switches on
	// Developer mode there. It blocks until that is done; an error only means the user has to
	// press the Developer mode switch.
	PrepareExtensionPage(browserID string, step func(msg string)) error
	// DragExtension starts a native drag of the folder extDir. It is called while the user holds
	// the mouse button down in PDM's window and returns when the button is released.
	DragExtension(extDir string) (dropped bool, err error)
}

// SystemProxy returns the proxy of the operating system for a request (nil = none). The
// Windows app sets it; elsewhere the usual environment variables are used.
var SystemProxy = func(u *url.URL) (*url.URL, error) {
	return http.ProxyFromEnvironment(&http.Request{URL: u})
}
