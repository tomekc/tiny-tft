package axs15231b

import (
	"bytes"
	"image/color"
	"testing"

	"tinygo.org/x/drivers/pixel"
)

var orange = color.RGBA{R: 255, G: 136, B: 24, A: 255}

// outside lists rectangles that do not fit a 480x320 display.
var outside = []struct{ x, y, width, height int16 }{
	{-1, 0, 10, 10},
	{0, -1, 10, 10},
	{471, 0, 10, 10},
	{0, 311, 10, 10},
	{480, 0, 1, 1},
	{0, 320, 1, 1},
	{479, 0, 32767, 1}, // x+width overflows int16
	{0, 319, 1, 32767},
}

func TestFillRectangle(t *testing.T) {
	for _, r := range []struct{ x, y, width, height int16 }{
		{0, 0, 1, 1},
		{30, 40, 7, 5},
		{470, 310, 10, 10},
		{0, 0, 480, 320},
	} {
		got := newDevice(t, &fakeBus{}, nil, 320, 480)
		want := newDevice(t, &fakeBus{}, nil, 320, 480)
		for y := r.y; y < r.y+r.height; y++ {
			for x := r.x; x < r.x+r.width; x++ {
				want.SetPixel(x, y, orange)
			}
		}
		if err := got.FillRectangle(r.x, r.y, r.width, r.height, orange); err != nil {
			t.Errorf("%v: %v", r, err)
		}
		if !bytes.Equal(got.buffer, want.buffer) {
			t.Errorf("%v: differs from the same pixels drawn with SetPixel", r)
		}
	}
}

func TestFillRectangleRejectsOutside(t *testing.T) {
	d := newDevice(t, &fakeBus{}, nil, 320, 480)
	for _, r := range append(outside, struct{ x, y, width, height int16 }{5, 5, 0, 3}, struct{ x, y, width, height int16 }{5, 5, 3, -1}) {
		if err := d.FillRectangle(r.x, r.y, r.width, r.height, orange); err == nil {
			t.Errorf("%v: no error", r)
		}
	}
	if !bytes.Equal(d.buffer, make([]byte, len(d.buffer))) {
		t.Error("a rejected rectangle changed the buffer")
	}
}

func TestFillScreen(t *testing.T) {
	d := newDevice(t, &fakeBus{}, nil, 320, 480)
	d.FillScreen(color.RGBA{R: 255})
	if !bytes.Equal(d.buffer, bytes.Repeat([]byte{0xF8, 0}, 320*480)) {
		t.Error("the screen is not all red")
	}
}

func TestDrawBitmap(t *testing.T) {
	img := pixel.NewImage[pixel.RGB565BE](3, 2)
	got := newDevice(t, &fakeBus{}, nil, 320, 480)
	want := newDevice(t, &fakeBus{}, nil, 320, 480)
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ { // every pixel differs, so a flip would show
			c := color.RGBA{R: uint8(x+1) * 64, G: uint8(y+1) * 64, B: 200}
			img.Set(x, y, pixel.NewColor[pixel.RGB565BE](c.R, c.G, c.B))
			want.SetPixel(int16(477+x), int16(318+y), c)
		}
	}
	if err := got.DrawBitmap(477, 318, img); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.buffer, want.buffer) {
		t.Error("differs from the same pixels drawn with SetPixel")
	}
}

func TestDrawBitmapRejectsOutside(t *testing.T) {
	d := newDevice(t, &fakeBus{}, nil, 320, 480)
	for _, r := range outside {
		img := pixel.NewImage[pixel.RGB565BE](int(r.width), int(r.height))
		img.FillSolidColor(0xFFFF)
		if err := d.DrawBitmap(r.x, r.y, img); err == nil {
			t.Errorf("%v: no error", r)
		}
	}
	if !bytes.Equal(d.buffer, make([]byte, len(d.buffer))) {
		t.Error("a rejected bitmap changed the buffer")
	}
}
