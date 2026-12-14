package jc3248w535

const (
	touchAddress = 0x3B
	touchRecord  = 8 // bytes for one finger
)

// touchRequest asks the controller for one touch record.
var touchRequest = []byte{0xB5, 0xAB, 0xA5, 0x5A, 0, 0, 0, touchRecord, 0, 0, 0}

// decodeTouch converts a touch record to landscape display coordinates.
func decodeTouch(r []byte) (x, y int16, touched bool) {
	if r[0] != 0 || r[1] == 0 {
		return 0, 0, false
	}
	// The top bits of each high byte are event flags.
	panelX := int16(r[2]&0x0F)<<8 | int16(r[3])
	panelY := int16(r[4]&0x0F)<<8 | int16(r[5])
	return min(panelY, panelHeight-1), panelWidth - 1 - min(panelX, panelWidth-1), true
}
