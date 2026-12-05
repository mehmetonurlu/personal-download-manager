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
	torrentProgID = "HizliIndir.torrent"
	magnetProgID  = "HizliIndir.magnet"
	capsKey       = `Software\HizliIndir\Capabilities`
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

// SetTorrentHandler makes Hızlı İndir open magnet links and .torrent files
// (current user only, no admin rights). Turning it off gives the previous
// program back its magnet links.
func SetTorrentHandler(exe string, on bool) error {
	const classes = `Software\Classes\`
	open := `"` + exe + `" "%1"`
	icon := `"` + exe + `",0`
	if on {
		if exe == "" {
			return errors.New("program yolu yok")
		}
		// .torrent files
		setDefault(classes+torrentProgID, "Torrent dosyası")
		setDefault(classes+torrentProgID+`\DefaultIcon`, icon)
		if err := setDefault(classes+torrentProgID+`\shell\open\command`, open); err != nil {
			return err
		}
		setDefault(classes+`.torrent`, torrentProgID)
		setValue(classes+`.torrent\OpenWithProgids`, torrentProgID, "")
		// magnet: links (remember who had them, to give them back later)
		cur := getDefault(registry.CURRENT_USER, classes+`magnet\shell\open\command`)
		if cur != "" && !ours(cur, exe) {
			setValue(`Software\HizliIndir`, "PrevMagnetCommand", cur)
		}
		setDefault(classes+`magnet`, "URL:Magnet bağlantısı")
		setValue(classes+`magnet`, "URL Protocol", "")
		setDefault(classes+`magnet\DefaultIcon`, icon)
		if err := setDefault(classes+`magnet\shell\open\command`, open); err != nil {
			return err
		}
		// listed under Windows "Varsayılan uygulamalar"
		setDefault(classes+magnetProgID, "Magnet bağlantısı")
		setValue(classes+magnetProgID, "URL Protocol", "")
		setDefault(classes+magnetProgID+`\shell\open\command`, open)
		setValue(capsKey, "ApplicationName", DisplayName)
		setValue(capsKey, "ApplicationDescription", "Video, dosya ve torrent indirici")
		setValue(capsKey+`\FileAssociations`, ".torrent", torrentProgID)
		setValue(capsKey+`\URLAssociations`, "magnet", magnetProgID)
		setValue(`Software\RegisteredApplications`, DisplayName, capsKey)
	} else {
		if ours(getDefault(registry.CURRENT_USER, classes+`magnet\shell\open\command`), "HizliIndir.exe") {
			prev := ""
			if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\HizliIndir`, registry.QUERY_VALUE); err == nil {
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
		deleteTree(registry.CURRENT_USER, `Software\HizliIndir`)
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
	return errors.New("Bilgisayarda VLC, PotPlayer ya da MPC bulunamadı. Her şeyi oynatan ücretsiz VLC'yi videolan.org adresinden kurabilirsin.")
}
