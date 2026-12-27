package win

type rect struct{ Left, Top, Right, Bottom int32 }

// sideBySide divides a screen's work area between PDM (at least w × h) and a browser window
// (at least bw wide). When both do not fit, the browser fills the screen and PDM covers its
// bottom left corner: the Developer mode switch is at the top right of the extensions page.
func sideBySide(work rect, w, h, bw int32, pdmRight bool) (pdm, browser rect) {
	sw, sh := work.Right-work.Left, work.Bottom-work.Top
	if sw < w+bw {
		pdm = rect{work.Left, work.Bottom - min(h, sh), work.Left + min(w, sw), work.Bottom}
		return pdm, work
	}
	pdm, browser = work, work
	if pdmRight {
		pdm.Left = work.Right - w
		browser.Right = pdm.Left
	} else {
		pdm.Right = work.Left + w
		browser.Left = pdm.Right
	}
	return pdm, browser
}
