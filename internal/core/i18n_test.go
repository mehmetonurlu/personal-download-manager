package core

import (
	"regexp"
	"strings"
	"testing"
)

func TestLang(t *testing.T) {
	old := SystemLang
	defer func() { SystemLang = old }()
	SystemLang = func() string { return "tr" }
	for in, want := range map[string]string{"auto": "tr", "": "tr", "tr": "tr", "en": "en", "xx": "tr"} {
		if got := Lang(Settings{Language: in}); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
	SystemLang = old
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	for in, want := range map[string]string{"tr_TR.UTF-8": "tr", "en_US.UTF-8": "en", "de_DE": "en", "": "en"} {
		t.Setenv("LANG", in)
		if got := SystemLang(); got != want {
			t.Errorf("LANG=%q → %q, want %q", in, got, want)
		}
	}
}

func TestTr(t *testing.T) {
	for _, c := range [][2]string{
		{Tr("tr", "PDM %s is ready", "1.3.0"), "PDM 1.3.0 hazır"},
		{Tr("en", "PDM %s is ready", "1.3.0"), "PDM 1.3.0 is ready"},
		{Tr("tr", "Exit"), "Çıkış"},
		{Tr("tr", "100% unknown text"), "100% unknown text"},
		{Tr("tr", "unknown %d", 5), "unknown 5"},
	} {
		if c[0] != c[1] {
			t.Errorf("got %q, want %q", c[0], c[1])
		}
	}
}

// A translation must take the same arguments as its English text, in the same order.
func TestTranslationsKeepTheirArguments(t *testing.T) {
	verb := regexp.MustCompile(`%[a-z%]`)
	for en, tr := range trTexts {
		a, b := verb.FindAllString(en, -1), verb.FindAllString(tr, -1)
		if strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("%q has %v, its translation has %v", en, a, b)
		}
		if tr == "" || strings.HasSuffix(en, "…") != strings.HasSuffix(tr, "…") {
			t.Errorf("%q → %q", en, tr)
		}
	}
}
