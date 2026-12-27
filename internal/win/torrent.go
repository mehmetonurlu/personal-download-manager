//go:build windows

package win

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

var pSHChangeNotify = shell32.NewProc("SHChangeNotify")

const (
	torrentProgID = "PDM.torrent"
	magnetProgID  = "PDM.magnet"
	capsKey       = `Software\PDM\Capabilities`
)

func setDefault(path, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue("", value)
}

func setValue(path, name, value string) {
	if k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS); err == nil {
		k.SetStringValue(name, value)
		k.Close()
	}
}

func getDefault(root registry.Key, path string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("")
	return v
}

func ours(cmd, exe string) bool {
	return exe != "" && strings.Contains(strings.ToLower(cmd), strings.ToLower(filepath.Base(exe)))
}

// SetTorrentHandler makes PDM open magnet links and .torrent files
// (current user only, no admin rights). Turning it off gives the previous
// program back its magnet links.
func SetTorrentHandler(exe string, on bool) error {
	const classes = `Software\Classes\`
	open := `"` + exe + `" "%1"`
	icon := `"` + exe + `",0`
	if on {
		if exe == "" {
			return errors.New("no program path")
		}
		// .torrent files
		setDefault(classes+torrentProgID, Tr("Torrent file"))
		setDefault(classes+torrentProgID+`\DefaultIcon`, icon)
		if err := setDefault(classes+torrentProgID+`\shell\open\command`, open); err != nil {
			return err
		}
		setDefault(classes+`.torrent`, torrentProgID)
		setValue(classes+`.torrent\OpenWithProgids`, torrentProgID, "")
		// magnet: links (remember who had them, to give them back later)
		cur := getDefault(registry.CURRENT_USER, classes+`magnet\shell\open\command`)
		if cur != "" && !ours(cur, exe) {
			setValue(`Software\PDM`, "PrevMagnetCommand", cur)
		}
		setDefault(classes+`magnet`, "URL:Magnet link")
		setValue(classes+`magnet`, "URL Protocol", "")
		setDefault(classes+`magnet\DefaultIcon`, icon)
		if err := setDefault(classes+`magnet\shell\open\command`, open); err != nil {
			return err
		}
		// listed under Windows "Default apps"
		setDefault(classes+magnetProgID, "Magnet link")
		setValue(classes+magnetProgID, "URL Protocol", "")
		setDefault(classes+magnetProgID+`\shell\open\command`, open)
		setValue(capsKey, "ApplicationName", DisplayName)
		setValue(capsKey, "ApplicationDescription", "Video, file and torrent downloader")
		setValue(capsKey+`\FileAssociations`, ".torrent", torrentProgID)
		setValue(capsKey+`\URLAssociations`, "magnet", magnetProgID)
		setValue(`Software\RegisteredApplications`, DisplayName, capsKey)
	} else {
		if ours(getDefault(registry.CURRENT_USER, classes+`magnet\shell\open\command`), "PDM.exe") {
			prev := ""
			if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\PDM`, registry.QUERY_VALUE); err == nil {
				prev, _, _ = k.GetStringValue("PrevMagnetCommand")
				k.Close()
			}
			if prev != "" {
				setDefault(classes+`magnet\shell\open\command`, prev)
			} else {
				deleteTree(registry.CURRENT_USER, classes+`magnet`)
			}
		}
		if getDefault(registry.CURRENT_USER, classes+`.torrent`) == torrentProgID {
			if k, err := registry.OpenKey(registry.CURRENT_USER, classes+`.torrent`, registry.SET_VALUE); err == nil {
				k.DeleteValue("")
				k.Close()
			}
		}
		if k, err := registry.OpenKey(registry.CURRENT_USER, classes+`.torrent\OpenWithProgids`, registry.SET_VALUE); err == nil {
			k.DeleteValue(torrentProgID)
			k.Close()
		}
		deleteTree(registry.CURRENT_USER, classes+torrentProgID)
		deleteTree(registry.CURRENT_USER, classes+magnetProgID)
		deleteTree(registry.CURRENT_USER, `Software\PDM`)
		if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\RegisteredApplications`, registry.SET_VALUE); err == nil {
			k.DeleteValue(DisplayName)
			k.Close()
		}
	}
	const shcneAssocChanged, shcnfIDList = 0x08000000, 0
	pSHChangeNotify.Call(shcneAssocChanged, shcnfIDList, 0, 0)
	return nil
}

// OpenInPlayer opens url in the first video player found: VLC, PotPlayer, MPC-HC or mpv.
func OpenInPlayer(url string) error {
	pf := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramW6432"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA") + `\Programs`}
	var cands []string
	if p := appPathLookup("vlc.exe"); p != "" {
		cands = append(cands, p)
	}
	for _, rel := range []string{`VideoLAN\VLC\vlc.exe`, `DAUM\PotPlayer\PotPlayerMini64.exe`, `DAUM\PotPlayer\PotPlayerMini.exe`,
		`MPC-HC\mpc-hc64.exe`, `MPC-BE x64\mpc-be64.exe`, `mpv\mpv.exe`} {
		for _, b := range pf {
			if b != "" && b != `\Programs` {
				cands = append(cands, filepath.Join(b, rel))
			}
		}
	}
	if p, err := exec.LookPath("mpv.exe"); err == nil {
		cands = append(cands, p)
	}
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			cmd := exec.Command(c, url)
			cmd.SysProcAttr = &syscall.SysProcAttr{}
			return cmd.Start()
		}
	}
	return errors.New(Tr("No VLC, PotPlayer or MPC was found on this computer. You can install VLC (free, plays everything) from videolan.org."))
}
