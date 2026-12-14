package jc3248w535

import "testing"

func TestDecodeTouch(t *testing.T) {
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
		x, y, touched := decodeTouch(tc.record)
		if x != tc.x || y != tc.y || touched != tc.touched {
			t.Errorf("%s: got %d, %d, %v, want %d, %d, %v", tc.name, x, y, touched, tc.x, tc.y, tc.touched)
		}
	}
}
