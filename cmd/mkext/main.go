// Command mkext packs the browser extension for the stores.
//
//	go run ./cmd/mkext [-o dist]
//
// It writes pdm-extension-chrome-<version>.zip (Chrome, Edge, Brave, Opera, Vivaldi) and
// pdm-extension-firefox-<version>.zip. Both come from the same extension/ folder; only the
// manifest differs. The same source always gives the same bytes.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"pdm"
	"pdm/internal/core"
)

type object = map[string]interface{}

func main() {
	out := flag.String("o", "dist", "output folder")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, b := range []string{"chrome", "firefox"} {
		data, err := pack(pdm.Extension(), b, core.AppVersion)
		if err != nil {
			log.Fatal(b, ": ", err)
		}
		dst := filepath.Join(*out, fmt.Sprintf("pdm-extension-%s-%s.zip", b, core.AppVersion))
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println(dst)
	}
}

// pack zips the extension with the manifest for one browser.
func pack(src fs.FS, browser, version string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error { // in the order of the names
		if err != nil || d.IsDir() {
			return err
		}
		// browser.json holds the key of one installation; it never belongs into a store
		if p == "browser.json" || strings.HasPrefix(path.Base(p), ".") {
			return nil
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		if p == "manifest.json" {
			if b, err = manifest(b, browser, version); err != nil {
				return err
			}
		}
		// a fixed date: the zip must not depend on when it was made
		w, err := zw.CreateHeader(&zip.FileHeader{Name: p, Method: zip.Deflate, Modified: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// manifest sets the version and, for Firefox, what differs from Chrome.
func manifest(b []byte, browser, version string) ([]byte, error) {
	var m object
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifest.json: %v", err)
	}
	m["version"] = version
	if browser == "firefox" {
		// Firefox runs an event page instead of a service worker
		bg, _ := m["background"].(object)
		worker, _ := bg["service_worker"].(string)
		if worker == "" {
			return nil, fmt.Errorf("manifest.json: no background.service_worker")
		}
		m["background"] = object{"scripts": []string{worker}}
		// Firefox's default policy also turns http:// into https://, and PDM listens on http://127.0.0.1
		m["content_security_policy"] = object{"extension_pages": "script-src 'self'; object-src 'self'"}
		m["browser_specific_settings"] = object{"gecko": object{
			"id":                          "pdm@mehmetonurlu.github.io",
			"strict_min_version":          "128.0",
			"data_collection_permissions": object{"required": []string{"none"}},
		}}
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false) // keep <all_urls> readable
	enc.SetIndent("", "  ")
	err := enc.Encode(m)
	return out.Bytes(), err
}
