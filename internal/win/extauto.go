//go:build windows

package win

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
)

//go:embed extauto.ps1
var extAutoScript string

// encodePS turns a script into PowerShell's -EncodedCommand form (UTF-16LE, base64).
func encodePS(script string) string {
	enc := utf16.Encode([]rune(script))
	b := make([]byte, len(enc)*2)
	for i, v := range enc {
		b[i*2] = byte(v)
		b[i*2+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// AutoInstallExtension opens the browser's extensions page in a new window and loads the
// unpacked extension from dir there, the way the user would (developer mode → "Load unpacked"
// → pick the folder), using UI Automation. step reports progress for the interface.
func AutoInstallExtension(id, dir string, step func(string)) error {
	var def *browserDef
	for i := range browserDefs {
		if browserDefs[i].id == id {
			def = &browserDefs[i]
		}
	}
	if def == nil || !def.supported {
		return errors.New("the extension cannot be installed automatically in this browser")
	}
	exe := findBrowser(*def)
	if exe == "" {
		return errors.New(def.name + " was not found")
	}
	if st, err := os.Stat(filepath.Join(dir, "manifest.json")); err != nil || st.IsDir() {
		return errors.New("the extension files are not ready")
	}

	step("Opening " + def.name + "…")
	open := exec.Command(exe, "--new-window", def.page)
	open.Dir = filepath.Dir(exe)
	if err := open.Start(); err != nil {
		return errors.New(def.name + " could not be opened: " + err.Error())
	}
	go open.Wait() // a running browser hands the request over and exits at once

	const timeout = 45
	ctx, cancel := context.WithTimeout(context.Background(), (timeout+15)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-STA",
		"-EncodedCommand", encodePS("[Console]::OutputEncoding=[Text.Encoding]::UTF8;"+extAutoScript))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Env = append(os.Environ(),
		"HZ_EXT_DIR="+dir,
		"HZ_PROC="+strings.TrimSuffix(strings.ToLower(def.exe), ".exe"),
		"HZ_TIMEOUT="+strconv.Itoa(timeout),
	)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var errBuf strings.Builder
	cmd.Stderr = &limitedWriter{b: &errBuf, n: 4096}
	if err := cmd.Start(); err != nil {
		return errors.New("PowerShell could not be started: " + err.Error())
	}
	result := ""
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		switch {
		case strings.HasPrefix(line, "STEP:"):
			step(strings.TrimPrefix(line, "STEP:"))
		case line == "OK" || strings.HasPrefix(line, "ERR:"):
			result = line
		}
	}
	werr := cmd.Wait()
	switch {
	case result == "OK":
		return nil
	case strings.HasPrefix(result, "ERR:"):
		return errors.New(strings.TrimPrefix(result, "ERR:"))
	case ctx.Err() != nil:
		return errors.New("timed out")
	case werr != nil:
		msg := strings.TrimSpace(errBuf.String())
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		if msg == "" {
			msg = werr.Error()
		}
		return errors.New("the automation did not work: " + msg)
	}
	return errors.New("the automation stopped halfway")
}

type limitedWriter struct {
	b *strings.Builder
	n int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if left := w.n - w.b.Len(); left > 0 {
		if len(p) > left {
			w.b.Write(p[:left])
		} else {
			w.b.Write(p)
		}
	}
	return len(p), nil
}
