package axs15231b

import (
	"errors"
	"image/color"

	"tinygo.org/x/drivers/pixel"
)

var errOutOfBounds = errors.New("axs15231b: area is empty or outside the display")

// FillRectangle fills an area of the frame buffer; call Display to show it.
// It draws nothing and returns an error if the area does not fit the display.
func (d *Device) FillRectangle(x, y, width, height int16, c color.RGBA) error {
	if !d.fits(x, y, width, height) {
		return errOutOfBounds
	}
	// The buffer holds columns, bottom to top: fill one, then copy it.
	start := d.offset(x, y+height-1)
	column := d.buffer[start : start+int(height)*2]
	for i := 0; i < len(column); i += 2 {
		column[i], column[i+1] = rgb565(c)
	}
	for i := 1; i < int(width); i++ {
		copy(d.buffer[start+i*int(d.width)*2:], column)
	}
	return nil
}

// FillScreen fills the whole frame buffer; call Display to show it.
func (d *Device) FillScreen(c color.RGBA) {
	w, h := d.Size()
	d.FillRectangle(0, 0, w, h, c) // the whole screen always fits
}

// DrawBitmap copies img to the frame buffer with its top left corner at x, y;
// call Display to show it. It draws nothing and returns an error if img does
// not fit the display.
func (d *Device) DrawBitmap(x, y int16, img pixel.Image[pixel.RGB565BE]) error {
	width, height := img.Size()
	if !d.fits(x, y, int16(width), int16(height)) {
		return errOutOfBounds
	}
	src := img.RawBuffer()
	for row := 0; row < height; row++ {
		dst := d.offset(x, y+int16(row))
		for col := 0; col < width; col++ {
			d.buffer[dst], d.buffer[dst+1] = src[0], src[1]
			src = src[2:]
			dst += int(d.width) * 2 // one column to the right
		}
	}
	return nil
}

// fits avoids x+width, which can overflow int16.
func (d *Device) fits(x, y, width, height int16) bool {
	w, h := d.Size()
	return x >= 0 && y >= 0 && width > 0 && height > 0 && width <= w-x && height <= h-y
}
