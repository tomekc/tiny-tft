// Package jc3248w535 drives the 480x320 AXS15231B touch display of the
// Guition JC3248W535 ESP32-S3 board.
package jc3248w535

import "image/color"

// Display size in landscape.
const (
	Width  = 480
	Height = 320
)

// The panel itself scans in portrait.
const (
	panelWidth  = Height
	panelHeight = Width
)

// frame holds RGB565 pixels in panel scan order, high byte first.
type frame [Width * Height * 2]byte

func (f *frame) set(x, y int16, c color.RGBA) {
	if x < 0 || y < 0 || x >= Width || y >= Height {
		return
	}
	// Rotate here: the panel cannot swap its axes reliably over QSPI.
	i := (int(x)*panelWidth + panelWidth - 1 - int(y)) * 2
	f[i] = c.R&0xF8 | c.G>>5
	f[i+1] = c.G<<3&0xE0 | c.B>>3
}
