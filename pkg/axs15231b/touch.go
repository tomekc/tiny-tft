package axs15231b

import "time"

const (
	touchAddress = 0x3B
	touchRecord  = 8 // bytes for one finger
)

// touchRequest asks the controller for one touch record.
var touchRequest = []byte{0xB5, 0xAB, 0xA5, 0x5A, 0, 0, 0, touchRecord, 0, 0, 0}

// Touch reports where the display is touched right now, in the coordinates
// SetPixel uses. It reads one finger. On an error the state is unknown, which
// is not the same as released.
func (d *Device) Touch() (x, y int16, touched bool, err error) {
	if err := d.touch.Tx(touchAddress, touchRequest, nil); err != nil {
		return 0, 0, false, err
	}
	time.Sleep(50 * time.Microsecond) // the controller needs time to answer
	r := make([]byte, touchRecord)
	if err := d.touch.Tx(touchAddress, nil, r); err != nil {
		return 0, 0, false, err
	}
	if r[0] != 0 || r[1] == 0 {
		return 0, 0, false, nil
	}
	// The top bits of each high byte are event flags.
	panelX := int16(r[2]&0x0F)<<8 | int16(r[3])
	panelY := int16(r[4]&0x0F)<<8 | int16(r[5])
	x, y = d.fromPanel(min(panelX, d.width-1), min(panelY, d.height-1))
	return x, y, true, nil
}
