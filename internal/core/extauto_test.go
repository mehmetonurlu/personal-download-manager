//go:build !windows

package core

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type autoPlatform struct {
	fakePlatform
	m    *Manager
	fail bool
}

func (a *autoPlatform) AutoInstallExtension(id, dir string, step func(string)) error {
	if _, err := os.Stat(filepath.Join(dir, "browser.json")); err != nil {
		return err
	}
	step("Geliştirici modu açılıyor…")
	if a.fail {
		return errors.New("Paketlenmemiş öğe yükle düğmesi bulunamadı")
	}
	go func() { time.Sleep(200 * time.Millisecond); a.m.SeenBrowser(id) }() // the extension calls in
	return nil
}

func runAutoInstall(t *testing.T, fail bool) []map[string]string {
	m, _ := newFixManager(t)
	p := &autoPlatform{m: m, fail: fail}
	s := &Server{M: m, Platform: p, Ext: os.DirFS("../../extension"), DataDir: t.TempDir(), Key: "anahtar"}
	ch := m.Broker.Subscribe()
	defer m.Broker.Unsubscribe(ch)
	req := httptest.NewRequest("POST", "/api/install-extension", strings.NewReader(`{"browser":"chrome","auto":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.hInstallExt(rec, req)
	if !strings.Contains(rec.Body.String(), `"auto":true`) {
		t.Fatalf("answer: %s", rec.Body.String())
	}
	var states []map[string]string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case b := <-ch:
			var ev struct {
				Type string            `json:"type"`
				Data map[string]string `json:"data"`
			}
			json.Unmarshal(b, &ev)
			if ev.Type != "extInstall" {
				continue
			}
			states = append(states, ev.Data)
			if ev.Data["state"] != "running" {
				return states
			}
		case <-timeout:
			t.Fatalf("no result, got %v", states)
		}
	}
}

func TestAutoInstallExtensionDone(t *testing.T) {
	st := runAutoInstall(t, false)
	if last := st[len(st)-1]; last["state"] != "done" || last["id"] != "chrome" {
		t.Fatalf("got %v", st)
	}
}

func TestAutoInstallExtensionFailureReported(t *testing.T) {
	st := runAutoInstall(t, true)
	if last := st[len(st)-1]; last["state"] != "failed" || !strings.Contains(last["msg"], "bulunamadı") {
		t.Fatalf("got %v", st)
	}
}
