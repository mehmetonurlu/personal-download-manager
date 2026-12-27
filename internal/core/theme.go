package core

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Palette is a colour theme the user can pick in Preferences > Appearance.
// The interface and the browser extension both take their colours from here.
type Palette struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Accent  string `json:"accent"`
	Accent2 string `json:"accent2"`
}

// Palettes lists the ready-made themes. "blue" is the original look and stays the default.
var Palettes = []Palette{
	{"blue", "Ocean", "#3b82f6", "#06b6d4"},
	{"purple", "Midnight", "#8b5cf6", "#d946ef"},
	{"green", "Emerald", "#10b981", "#84cc16"},
	{"teal", "Turquoise", "#14b8a6", "#22d3ee"},
	{"orange", "Sunset", "#f97316", "#f59e0b"},
	{"pink", "Pink", "#ec4899", "#f43f5e"},
	{"red", "Ember", "#ef4444", "#f97316"},
	{"gray", "Graphite", "#64748b", "#94a3b8"},
}

func validPalette(id string) bool {
	if id == "custom" {
		return true
	}
	for _, p := range Palettes {
		if p.ID == id {
			return true
		}
	}
	return false
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func isHexColor(s string) bool { return hexColorRe.MatchString(s) }

// ThemeColors returns the two accent colours (gradient start/end) of the chosen theme.
func ThemeColors(s Settings) (string, string) {
	if s.Palette == "custom" && isHexColor(s.AccentColor) {
		return strings.ToLower(s.AccentColor), shiftHue(s.AccentColor, 32)
	}
	for _, p := range Palettes {
		if p.ID == s.Palette {
			return p.Accent, p.Accent2
		}
	}
	return Palettes[0].Accent, Palettes[0].Accent2
}

// shiftHue rotates a colour around the colour wheel (used for the custom gradient's second colour).
func shiftHue(hex string, deg float64) string {
	r, _ := strconv.ParseUint(hex[1:3], 16, 8)
	g, _ := strconv.ParseUint(hex[3:5], 16, 8)
	b, _ := strconv.ParseUint(hex[5:7], 16, 8)
	h, s, l := rgbToHsl(float64(r)/255, float64(g)/255, float64(b)/255)
	h = math.Mod(h+deg+360, 360)
	rr, gg, bb := hslToRgb(h, s, l)
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(rr*255)), int(math.Round(gg*255)), int(math.Round(bb*255)))
}

func rgbToHsl(r, g, b float64) (h, s, l float64) {
	max, min := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func hslToRgb(h, s, l float64) (float64, float64, float64) {
	if s == 0 {
		return l, l, l
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	f := func(t float64) float64 {
		t = math.Mod(t+1, 1)
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	h /= 360
	return f(h + 1.0/3), f(h), f(h - 1.0/3)
}

var langRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})?$`)

// cleanLangs normalises the subtitle language list ("tr, en" → "tr,en").
func cleanLangs(s string) string {
	var out []string
	seen := map[string]bool{}
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		f = strings.ToLower(strings.TrimSpace(f))
		if langRe.MatchString(f) && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return "en"
	}
	return strings.Join(out, ",")
}

// subLangsArg turns "tr,en" into yt-dlp's pattern list: each language and its
// regional/auto-translated variants ("tr.*"), never live chat.
func subLangsArg(s string) string {
	var p []string
	for _, l := range strings.Split(cleanLangs(s), ",") {
		p = append(p, regexp.QuoteMeta(l)+"(-.*)?")
	}
	return strings.Join(p, ",") + ",-live_chat"
}
