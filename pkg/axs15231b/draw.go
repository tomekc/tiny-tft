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
	// Opposite corners of the area on the panel, in either order.
	x0, y0 := d.toPanel(x, y)
	x1, y1 := d.toPanel(x+width-1, y+height-1)
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)

	// Fill the first panel row, then copy it to the others.
	stride := int(d.width) * 2
	start := int(y0)*stride + int(x0)*2
	row := d.buffer[start : start+int(x1-x0+1)*2]
	for i := 0; i < len(row); i += 2 {
		row[i], row[i+1] = rgb565(c)
	}
	for i := 1; i <= int(y1-y0); i++ {
		copy(d.buffer[start+i*stride:], row)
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
	right := d.offset(1, 0) - d.offset(0, 0) // one display pixel to the right
	for row := 0; row < height; row++ {
		dst := d.offset(x, y+int16(row))
		for col := 0; col < width; col++ {
			d.buffer[dst], d.buffer[dst+1] = src[0], src[1]
			src = src[2:]
			dst += right
		}
	}
	return nil
}

// fits avoids x+width, which can overflow int16.
func (d *Device) fits(x, y, width, height int16) bool {
	w, h := d.Size()
	return x >= 0 && y >= 0 && width > 0 && height > 0 && width <= w-x && height <= h-y
}
