//go:build windows

package win

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	AppKey       = "PDM"
	Protocol     = "pdm"
	DisplayName  = "Personal Download Manager"
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + AppKey
)

func SetAutostart(exe string, on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		err := k.DeleteValue(AppKey)
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	return k.SetStringValue(AppKey, `"`+exe+`" --tray`)
}

func RegisterProtocol(exe string) error {
	base := `Software\Classes\` + Protocol
	k, _, err := registry.CreateKey(registry.CURRENT_USER, base, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	k.SetStringValue("", "URL:"+DisplayName)
	k.SetStringValue("URL Protocol", "")
	k.Close()
	if k, _, err = registry.CreateKey(registry.CURRENT_USER, base+`\DefaultIcon`, registry.ALL_ACCESS); err == nil {
		k.SetStringValue("", `"`+exe+`",0`)
		k.Close()
	}
	k, _, err = registry.CreateKey(registry.CURRENT_USER, base+`\shell\open\command`, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue("", `"`+exe+`" "%1"`)
}

type UninstallInfo struct {
	InstallDir string
	Exe        string
	Version    string
	SizeKB     uint32
}

func WriteUninstallEntry(i UninstallInfo) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallKey, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	k.SetStringValue("DisplayName", DisplayName)
	k.SetStringValue("DisplayVersion", i.Version)
	k.SetStringValue("Publisher", DisplayName)
	k.SetStringValue("DisplayIcon", i.Exe+",0")
	k.SetStringValue("InstallLocation", i.InstallDir)
	k.SetStringValue("UninstallString", `"`+i.Exe+`" --uninstall`)
	k.SetStringValue("QuietUninstallString", `"`+i.Exe+`" --uninstall --quiet`)
	k.SetDWordValue("NoModify", 1)
	k.SetDWordValue("NoRepair", 1)
	k.SetDWordValue("EstimatedSize", i.SizeKB)
	return nil
}

// InstalledDir returns the install folder recorded in the registry, if any.
func InstalledDir() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("InstallLocation")
	return v
}

func deleteTree(root registry.Key, path string) {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err == nil {
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			deleteTree(root, path+`\`+n)
		}
	}
	registry.DeleteKey(root, path)
}

func RemoveRegistration() {
	SetAutostart("", false)
	deleteTree(registry.CURRENT_USER, `Software\Classes\`+Protocol)
	deleteTree(registry.CURRENT_USER, uninstallKey)
	SetTorrentHandler("", false)
}

func StartMenuShortcut() string {
	return filepath.Join(KnownFolder(windows.FOLDERID_Programs), DisplayName+".lnk")
}

func DesktopShortcut() string {
	return filepath.Join(KnownFolder(windows.FOLDERID_Desktop), DisplayName+".lnk")
}

// CreateShortcut writes a .lnk file using the Windows Script Host COM object.
func CreateShortcut(lnk, target, args, workDir, desc string) error {
	_ = os.MkdirAll(filepath.Dir(lnk), 0o755)
	_, err := PowerShell(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut(` + PSQuote(lnk) + `);` +
		`$s.TargetPath=` + PSQuote(target) + `;$s.Arguments=` + PSQuote(args) + `;$s.WorkingDirectory=` + PSQuote(workDir) +
		`;$s.IconLocation=` + PSQuote(target+",0") + `;$s.Description=` + PSQuote(desc) + `;$s.Save()`)
	return err
}

// KillRunning ends other running copies of the app (by image name), except this process.
func KillRunning(image string) {
	cmd := exec.Command("taskkill", "/F", "/IM", image, "/FI", "PID ne "+strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = cmd.Run()
}

// DeleteLater removes a folder a few seconds after this process exits.
func DeleteLater(dir string) {
	dir = strings.TrimRight(dir, `\`)
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
		CmdLine:       `cmd.exe /c ping -n 4 127.0.0.1 >nul & rmdir /s /q "` + dir + `"`,
	}
	cmd.Dir = os.TempDir()
	_ = cmd.Start()
}

// WebView2Installed reports whether the Edge WebView2 runtime is present.
func WebView2Installed() bool {
	const id = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	paths := []struct {
		root registry.Key
		p    string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + id},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + id},
		{registry.CURRENT_USER, `Software\Microsoft\EdgeUpdate\Clients\` + id},
	}
	for _, x := range paths {
		k, err := registry.OpenKey(x.root, x.p, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, _ := k.GetStringValue("pv")
		k.Close()
		if v != "" && v != "0.0.0.0" {
			return true
		}
	}
	return false
}

// SingleInstanceLock creates a named mutex; false means another process holds it.
func SingleInstanceLock(name string) bool {
	h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(name))
	if err == windows.ERROR_ALREADY_EXISTS {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return false
	}
	return true // the handle stays open for the life of the process
}

const WebView2DownloadURL = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
