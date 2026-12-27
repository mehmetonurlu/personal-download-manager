package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"pdm"
)

func unzip(t *testing.T, b []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if files[f.Name], err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func TestPack(t *testing.T) {
	for _, browser := range []string{"chrome", "firefox"} {
		a, err := pack(pdm.Extension(), browser, "9.8.7")
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := pack(pdm.Extension(), browser, "9.8.7"); !bytes.Equal(a, b) {
			t.Errorf("%s: two runs differ", browser)
		}
		files := unzip(t, a)
		var m struct {
			Name, Version string
			Background    map[string]interface{}
			Gecko         interface{} `json:"browser_specific_settings"`
		}
		if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
			t.Fatal(err)
		}
		ff := browser == "firefox"
		if m.Version != "9.8.7" || m.Name != "__MSG_extName__" || (m.Background["scripts"] != nil) != ff || (m.Background["service_worker"] != nil) == ff || (m.Gecko != nil) != ff {
			t.Errorf("%s: wrong manifest: %s", browser, files["manifest.json"])
		}
	}
}

// the key of one installation must never get into a store
func TestPackLeavesTheKeyOut(t *testing.T) {
	src := fstest.MapFS{
		"manifest.json": {Data: []byte(`{"background":{"service_worker":"b.js"}}`)},
		"browser.json":  {Data: []byte(`{"key":"secret"}`)},
		".DS_Store":     {Data: []byte("x")},
	}
	b, err := pack(src, "firefox", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if files := unzip(t, b); len(files) != 1 {
		t.Errorf("unexpected files: %d", len(files))
	}
}

// every text exists in every language
func TestLocales(t *testing.T) {
	read := func(lang string) map[string]struct{ Message string } {
		b, err := fs.ReadFile(pdm.Extension(), "_locales/"+lang+"/messages.json")
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]struct{ Message string }{}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(lang, ": ", err)
		}
		return m
	}
	en, tr := read("en"), read("tr")
	for k := range en {
		if en[k].Message == "" || tr[k].Message == "" {
			t.Errorf("%s: missing text", k)
		}
	}
	if len(en) != len(tr) {
		t.Errorf("en has %d texts, tr %d", len(en), len(tr))
	}
}
