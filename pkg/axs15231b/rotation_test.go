package axs15231b

import (
	"bytes"
	"image/color"
	"testing"

	"tinygo.org/x/drivers"
	"tinygo.org/x/drivers/pixel"
)

// rotated returns a 30x50 panel in the given rotation.
func rotated(t *testing.T, touch *fakeTouch, rotation drivers.Rotation) *Device {
	t.Helper()
	d := newDevice(t, &fakeBus{}, touch, 30, 50)
	if err := d.SetRotation(rotation); err != nil {
		t.Fatal(err)
	}
	if d.Rotation() != rotation {
		t.Fatalf("Rotation() = %d, want %d", d.Rotation(), rotation)
	}
	return d
}

// lit returns the panel position of the only white pixel.
func lit(t *testing.T, d *Device) (x, y int) {
	t.Helper()
	i := bytes.IndexByte(d.buffer, 0xFF) / 2
	if i < 0 || bytes.Count(d.buffer, []byte{0xFF}) != 2 {
		t.Fatal("want exactly one white pixel")
	}
	return i % 30, i / 30
}

func TestRotation(t *testing.T) {
	for _, tc := range []struct {
		rotation       drivers.Rotation
		w, h           int16
		panelX, panelY int // where the pixel at x=3, y=7 lands
	}{
		{drivers.Rotation0, 30, 50, 3, 7},
		{drivers.Rotation90, 50, 30, 29 - 7, 3},
		{drivers.Rotation180, 30, 50, 29 - 3, 49 - 7},
		{drivers.Rotation270, 50, 30, 7, 49 - 3},
	} {
		touch := &fakeTouch{record: []byte{0, 1, 0, byte(tc.panelX), 0, byte(tc.panelY), 0, 0}}
		d := rotated(t, touch, tc.rotation)
		if w, h := d.Size(); w != tc.w || h != tc.h {
			t.Errorf("rotation %d: Size() = %d, %d, want %d, %d", tc.rotation, w, h, tc.w, tc.h)
		}
		d.SetPixel(3, 7, color.RGBA{R: 255, G: 255, B: 255})
		if x, y := lit(t, d); x != tc.panelX || y != tc.panelY {
			t.Errorf("rotation %d: pixel at panel %d, %d, want %d, %d", tc.rotation, x, y, tc.panelX, tc.panelY)
		}
		if x, y, touched, err := d.Touch(); x != 3 || y != 7 || !touched || err != nil {
			t.Errorf("rotation %d: Touch() = %d, %d, %v, %v, want 3, 7", tc.rotation, x, y, touched, err)
		}
	}
}

func TestRotatedDrawingMatchesSetPixel(t *testing.T) {
	for rotation := drivers.Rotation(drivers.Rotation0); rotation <= drivers.Rotation270; rotation++ {
		rect, bitmap, want := rotated(t, nil, rotation), rotated(t, nil, rotation), rotated(t, nil, rotation)
		w, h := want.Size()

		for y := h - 5; y < h; y++ { // touches the bottom right corner
			for x := w - 4; x < w; x++ {
				want.SetPixel(x, y, orange)
			}
		}
		if err := rect.FillRectangle(w-4, h-5, 4, 5, orange); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(rect.buffer, want.buffer) {
			t.Errorf("rotation %d: FillRectangle differs", rotation)
		}

		want.FillScreen(color.RGBA{})
		img := pixel.NewImage[pixel.RGB565BE](4, 5)
		for y := 0; y < 5; y++ {
			for x := 0; x < 4; x++ { // every pixel differs, so a flip would show
				c := color.RGBA{R: uint8(x+1) * 48, G: uint8(y+1) * 48, B: 200}
				img.Set(x, y, pixel.NewColor[pixel.RGB565BE](c.R, c.G, c.B))
				want.SetPixel(w-4+int16(x), h-5+int16(y), c)
			}
		}
		if err := bitmap.DrawBitmap(w-4, h-5, img); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bitmap.buffer, want.buffer) {
			t.Errorf("rotation %d: DrawBitmap differs", rotation)
		}
	}
}

func TestMirroredRotationIsRefused(t *testing.T) {
	d := rotated(t, nil, drivers.Rotation180)
	if err := d.SetRotation(drivers.Rotation0Mirror); err == nil {
		t.Error("SetRotation: no error")
	}
	if d.Rotation() != drivers.Rotation180 {
		t.Error("a refused rotation was applied")
	}
	if _, err := New(&fakeBus{}, nil, Config{Width: 2, Height: 2, Rotation: drivers.Rotation0Mirror, Buffer: make([]byte, 8)}); err == nil {
		t.Error("New: no error")
	}
}
