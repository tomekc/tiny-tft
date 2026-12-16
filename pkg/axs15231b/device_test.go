package axs15231b

import (
	"bytes"
	"errors"
	"image/color"
	"testing"

	"tinygo.org/x/drivers"
)

type transaction struct{ header, data []byte }

type fakeBus struct {
	sent []transaction
	err  error
}

func (b *fakeBus) Tx(header, data []byte) error {
	b.sent = append(b.sent, transaction{bytes.Clone(header), bytes.Clone(data)})
	return b.err
}

// fakeTouch answers every read with record.
type fakeTouch struct {
	record []byte
	err    error
}

func (f *fakeTouch) Tx(addr uint16, w, r []byte) error {
	copy(r, f.record)
	return f.err
}

func newDevice(t *testing.T, bus *fakeBus, touch *fakeTouch, width, height int16) *Device {
	t.Helper()
	buffer := bytes.Repeat([]byte{0xAA}, int(width)*int(height)*2)
	d, err := New(bus, touch, Config{Width: width, Height: height, Rotation: drivers.Rotation90, Buffer: buffer})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNewShowsBlack(t *testing.T) {
	bus := &fakeBus{}
	newDevice(t, bus, nil, 320, 480)
	last := bus.sent[len(bus.sent)-1]
	if !bytes.Equal(last.data, make([]byte, 320*480*2)) {
		t.Error("the first frame is not black")
	}
}

func TestNewRejectsWrongBuffer(t *testing.T) {
	if _, err := New(&fakeBus{}, nil, Config{Width: 320, Height: 480, Buffer: make([]byte, 10)}); err == nil {
		t.Error("no error for a short buffer")
	}
}

func TestNewReportsBusError(t *testing.T) {
	want := errors.New("bus")
	_, err := New(&fakeBus{err: want}, nil, Config{Width: 2, Height: 4, Buffer: make([]byte, 16)})
	if err != want {
		t.Errorf("got %v, want %v", err, want)
	}
}

func TestDisplay(t *testing.T) {
	bus := &fakeBus{}
	d := newDevice(t, bus, nil, 180, 640)
	if w, h := d.Size(); w != 640 || h != 180 {
		t.Errorf("Size() = %d, %d, want 640, 180", w, h)
	}
	bus.sent = nil
	d.SetPixel(0, 179, color.RGBA{R: 255})
	if err := d.Display(); err != nil {
		t.Fatal(err)
	}
	want := []transaction{
		{[]byte{0x02, 0, 0x2B, 0, 0, 0, 0x02, 0x7F}, nil}, // rows 0-639
		{[]byte{0x02, 0, 0x2A, 0, 0, 0, 0x00, 0xB3}, nil}, // columns 0-179
		{[]byte{0x32, 0, 0x2C, 0}, append([]byte{0xF8, 0}, make([]byte, 180*640*2-2)...)},
	}
	if len(bus.sent) != len(want) {
		t.Fatalf("sent %d transactions, want %d", len(bus.sent), len(want))
	}
	for i, w := range want {
		if !bytes.Equal(bus.sent[i].header, w.header) || !bytes.Equal(bus.sent[i].data, w.data) {
			t.Errorf("transaction %d: header % x with %d data bytes, want % x with %d", i, bus.sent[i].header, len(bus.sent[i].data), w.header, len(w.data))
		}
	}
}

func TestSetPixel(t *testing.T) {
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
		d := newDevice(t, &fakeBus{}, nil, 320, 480)
		d.SetPixel(tc.x, tc.y, tc.c)
		if d.buffer[tc.at] != tc.hi || d.buffer[tc.at+1] != tc.lo {
			t.Errorf("SetPixel(%d, %d, %v) = %02x %02x, want %02x %02x", tc.x, tc.y, tc.c, d.buffer[tc.at], d.buffer[tc.at+1], tc.hi, tc.lo)
		}
	}
}

func TestSetPixelIgnoresOutside(t *testing.T) {
	d := newDevice(t, &fakeBus{}, nil, 320, 480)
	white := color.RGBA{R: 255, G: 255, B: 255}
	d.SetPixel(-1, 5, white)
	d.SetPixel(5, -1, white)
	d.SetPixel(480, 5, white)
	d.SetPixel(5, 320, white)
	if !bytes.Equal(d.buffer, make([]byte, len(d.buffer))) {
		t.Error("pixel outside the panel changed the buffer")
	}
}

func TestTouch(t *testing.T) {
	for _, tc := range []struct {
		name    string
		record  []byte
		x, y    int16
		touched bool
	}{
		{"idle", []byte{0, 0, 0, 0, 0, 0, 0, 0}, 0, 0, false},
		{"not a touch record", []byte{0xFF, 1, 0, 10, 0, 10, 0, 0}, 0, 0, false},
		// The controller reports portrait x, y; the top left corner is x=319, y=0.
		{"top left", []byte{0, 1, 0x01, 0x3F, 0, 0, 0, 0}, 0, 0, true},
		{"bottom left", []byte{0, 1, 0, 0, 0, 0, 0, 0}, 0, 319, true},
		{"bottom right", []byte{0, 1, 0, 0, 0x01, 0xDF, 0, 0}, 479, 319, true},
		{"event flags ignored", []byte{0, 1, 0x80, 100, 0x10, 200, 0, 0}, 200, 219, true},
		{"past the edge", []byte{0, 1, 0x01, 0x40, 0x01, 0xE0, 0, 0}, 479, 0, true},
	} {
		d := newDevice(t, &fakeBus{}, &fakeTouch{record: tc.record}, 320, 480)
		x, y, touched, err := d.Touch()
		if err != nil || x != tc.x || y != tc.y || touched != tc.touched {
			t.Errorf("%s: got %d, %d, %v, %v, want %d, %d, %v", tc.name, x, y, touched, err, tc.x, tc.y, tc.touched)
		}
	}
}

func TestTouchReportsBusError(t *testing.T) {
	want := errors.New("bus")
	d := newDevice(t, &fakeBus{}, &fakeTouch{err: want}, 320, 480)
	if _, _, _, err := d.Touch(); err != want {
		t.Errorf("got %v, want %v", err, want)
	}
}
