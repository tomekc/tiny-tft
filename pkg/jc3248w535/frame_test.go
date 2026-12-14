package jc3248w535

import (
	"image/color"
	"testing"
)

func TestFrameSet(t *testing.T) {
	for _, tc := range []struct {
		x, y   int16
		c      color.RGBA
		at     int
		hi, lo byte
	}{
		// The panel scans from the bottom left corner, up the left edge first.
		{0, 319, color.RGBA{R: 255}, 0, 0xF8, 0x00},
		{0, 0, color.RGBA{G: 255}, 319 * 2, 0x07, 0xE0},
		{1, 319, color.RGBA{B: 255}, 320 * 2, 0x00, 0x1F},
		{479, 0, color.RGBA{R: 255, G: 255, B: 255}, 320*480*2 - 2, 0xFF, 0xFF},
	} {
		var f frame
		f.set(tc.x, tc.y, tc.c)
		if f[tc.at] != tc.hi || f[tc.at+1] != tc.lo {
			t.Errorf("set(%d, %d, %v) = %02x %02x, want %02x %02x", tc.x, tc.y, tc.c, f[tc.at], f[tc.at+1], tc.hi, tc.lo)
		}
	}
}

func TestFrameSetIgnoresOutside(t *testing.T) {
	var f frame
	white := color.RGBA{R: 255, G: 255, B: 255}
	f.set(-1, 5, white)
	f.set(5, -1, white)
	f.set(Width, 5, white)
	f.set(5, Height, white)
	if f != (frame{}) {
		t.Error("pixel outside the panel changed the frame")
	}
}
