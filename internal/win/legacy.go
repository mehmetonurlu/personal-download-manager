//go:build windows

package win

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Up to version 1.0.8 the program was called "Hızlı İndir" (HizliIndir.exe). These are the
// names it used; the PDM installer removes that installation and takes its place. The old
// data folder (%LOCALAPPDATA%\HizliIndir) is NOT removed: PDM keeps using it, so settings,
// the download list and the browser extensions (which browsers load from that folder) stay.
const (
	legacyKey     = "HizliIndir"
	legacyExe     = "HizliIndir.exe"
	legacyProto   = "hizliindir"
	legacyDisplay = "Hızlı İndir"
)

// RemoveLegacy removes an installation made under the old name. It returns its folder ("" if
// there was none).
func RemoveLegacy() string {
	unk := `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + legacyKey
	dir := ""
	if k, err := registry.OpenKey(registry.CURRENT_USER, unk, registry.QUERY_VALUE); err == nil {
		dir, _, _ = k.GetStringValue("InstallLocation")
		k.Close()
	}
	KillRunning(legacyExe)

	// start with Windows
	if k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
		k.DeleteValue(legacyKey)
		k.Close()
	}
	// hizliindir:// links
	const classes = `Software\Classes\`
	deleteTree(registry.CURRENT_USER, classes+legacyProto)

	// magnet links and .torrent files: give magnet links back to whoever had them before
	if strings.Contains(strings.ToLower(getDefault(registry.CURRENT_USER, classes+`magnet\shell\open\command`)), strings.ToLower(legacyExe)) {
		prev := ""
		if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\`+legacyKey, registry.QUERY_VALUE); err == nil {
			prev, _, _ = k.GetStringValue("PrevMagnetCommand")
			k.Close()
		}
		if prev != "" {
			setDefault(classes+`magnet\shell\open\command`, prev)
		} else {
			deleteTree(registry.CURRENT_USER, classes+`magnet`)
		}
	}
	if getDefault(registry.CURRENT_USER, classes+`.torrent`) == legacyKey+".torrent" {
		if k, err := registry.OpenKey(registry.CURRENT_USER, classes+`.torrent`, registry.SET_VALUE); err == nil {
			k.DeleteValue("")
			k.Close()
		}
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, classes+`.torrent\OpenWithProgids`, registry.SET_VALUE); err == nil {
		k.DeleteValue(legacyKey + ".torrent")
		k.Close()
	}
	deleteTree(registry.CURRENT_USER, classes+legacyKey+".torrent")
	deleteTree(registry.CURRENT_USER, classes+legacyKey+".magnet")
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\RegisteredApplications`, registry.SET_VALUE); err == nil {
		k.DeleteValue(legacyDisplay)
		k.Close()
	}
	deleteTree(registry.CURRENT_USER, `Software\`+legacyKey)
	deleteTree(registry.CURRENT_USER, unk)

	// shortcuts
	os.Remove(filepath.Join(KnownFolder(windows.FOLDERID_Programs), legacyDisplay+".lnk"))
	os.Remove(filepath.Join(KnownFolder(windows.FOLDERID_Desktop), legacyDisplay+".lnk"))

	// program files (only a folder that really is the old program's)
	if dir != "" && strings.EqualFold(filepath.Base(dir), legacyKey) {
		if _, err := os.Stat(filepath.Join(dir, legacyExe)); err == nil {
			for i := 0; i < 5; i++ {
				if os.RemoveAll(dir) == nil {
					break
				}
				time.Sleep(700 * time.Millisecond) // WebView2 helper processes may still be closing
			}
		}
	}
	return dir
}

// LegacyInstalled reports whether the program is installed under its old name.
func LegacyInstalled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\`+legacyKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}
