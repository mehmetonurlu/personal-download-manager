//go:build windows

package core

import (
	"context"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

const exeSuffix = ".exe"

const createNoWindow = 0x08000000

func HideConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}

func killTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	k := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F")
	HideConsole(k)
	if err := k.Run(); err != nil {
		_ = cmd.Process.Kill()
	}
}

func execCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	HideConsole(cmd)
	// On cancel stop the whole tree: yt-dlp.exe runs its real work in a child process that
	// would otherwise keep going (and keep the output pipe open, so Wait would hang).
	cmd.Cancel = func() error { killTree(cmd); return nil }
	cmd.WaitDelay = 3 * time.Second
	return cmd
}
