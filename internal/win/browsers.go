//go:build windows

package win

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows/registry"

	"pdm/internal/core"
)

type browserDef struct {
	id, name, exe, page string
	rel                 []string // paths relative to Program Files / LocalAppData
	appPath             bool
	supported           bool
	store               bool // installed from the browser's add-on site
}

var browserDefs = []browserDef{
	{id: "chrome", name: "Google Chrome", exe: "chrome.exe", page: "chrome://extensions", rel: []string{`Google\Chrome\Application\chrome.exe`}, appPath: true, supported: true},
	{id: "edge", name: "Microsoft Edge", exe: "msedge.exe", page: "edge://extensions", rel: []string{`Microsoft\Edge\Application\msedge.exe`}, appPath: true, supported: true},
	{id: "brave", name: "Brave", exe: "brave.exe", page: "brave://extensions", rel: []string{`BraveSoftware\Brave-Browser\Application\brave.exe`}, appPath: true, supported: true},
	{id: "opera", name: "Opera", exe: "opera.exe", page: "opera://extensions", rel: []string{`Programs\Opera\opera.exe`, `Opera\opera.exe`}, supported: true},
	{id: "operagx", name: "Opera GX", exe: "opera.exe", page: "opera://extensions", rel: []string{`Programs\Opera GX\opera.exe`, `Opera GX\opera.exe`}, supported: true},
	{id: "vivaldi", name: "Vivaldi", exe: "vivaldi.exe", page: "vivaldi://extensions", rel: []string{`Vivaldi\Application\vivaldi.exe`}, appPath: true, supported: true},
	{id: "yandex", name: "Yandex Browser", exe: "browser.exe", page: "browser://extensions", rel: []string{`Yandex\YandexBrowser\Application\browser.exe`}, supported: true},
	{id: "firefox", name: "Mozilla Firefox", exe: "firefox.exe", page: "about:addons", rel: []string{`Mozilla Firefox\firefox.exe`}, appPath: true, supported: true, store: true},
}

func appPathLookup(exe string) string {
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, err := registry.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+exe, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, _ := k.GetStringValue("")
		k.Close()
		if v != "" {
			if _, err := os.Stat(v); err == nil {
				return v
			}
		}
	}
	return ""
}

func findBrowser(d browserDef) string {
	bases := []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramW6432")}
	for _, rel := range d.rel {
		for _, b := range bases {
			if b == "" {
				continue
			}
			p := filepath.Join(b, rel)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	if d.appPath {
		return appPathLookup(d.exe)
	}
	return ""
}

func Browsers() []core.BrowserInfo {
	var out []core.BrowserInfo
	for _, d := range browserDefs {
		p, note := findBrowser(d), ""
		if d.store {
			note = Tr("The extension is installed from Mozilla's add-on site once it is published there.")
			if core.FirefoxAddonURL != "" {
				note = Tr("The extension is installed from Mozilla's add-on site.")
			}
		}
		out = append(out, core.BrowserInfo{ID: d.id, Name: d.name, Installed: p != "", Path: p, Supported: d.supported, Store: d.store, Note: note, ExtPageURL: d.page})
	}
	return out
}

// browserPath finds an installed browser by its id.
func browserPath(id string) (d browserDef, exe string, err error) {
	for _, d = range browserDefs {
		if d.id == id {
			if exe = findBrowser(d); exe == "" {
				return d, "", errors.New(Tr("%s was not found", d.name))
			}
			return d, exe, nil
		}
	}
	return browserDef{}, "", errors.New(Tr("This browser is not supported"))
}

// OpenURL opens an address in one particular browser.
func OpenURL(id, addr string) error {
	_, exe, err := browserPath(id)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, addr)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
