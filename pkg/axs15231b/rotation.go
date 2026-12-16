package axs15231b

import (
	"errors"

	"tinygo.org/x/drivers"
)

// Rotation returns the current rotation.
func (d *Device) Rotation() drivers.Rotation { return d.rotation }

// SetRotation turns the picture clockwise and changes Size, drawing and Touch
// to match. It does not turn what is already drawn, so draw everything again.
// Mirrored rotations are not supported.
func (d *Device) SetRotation(rotation drivers.Rotation) error {
	if rotation > drivers.Rotation270 {
		return errors.New("axs15231b: mirrored rotation is not supported")
	}
	d.rotation = rotation
	return nil
}

// Size returns the size in pixels in the current rotation.
func (d *Device) Size() (x, y int16) {
	if d.rotation == drivers.Rotation90 || d.rotation == drivers.Rotation270 {
		return d.height, d.width
	}
	return d.width, d.height
}

// toPanel converts display to panel coordinates. The driver rotates in software
// because the panel cannot swap its axes reliably over QSPI.
func (d *Device) toPanel(x, y int16) (panelX, panelY int16) {
	switch d.rotation {
	case drivers.Rotation90:
		return d.width - 1 - y, x
	case drivers.Rotation180:
		return d.width - 1 - x, d.height - 1 - y
	case drivers.Rotation270:
		return y, d.height - 1 - x
	}
	return x, y
}

// fromPanel is the inverse of toPanel.
func (d *Device) fromPanel(panelX, panelY int16) (x, y int16) {
	switch d.rotation {
	case drivers.Rotation90:
		return panelY, d.width - 1 - panelX
	case drivers.Rotation180:
		return d.width - 1 - panelX, d.height - 1 - panelY
	case drivers.Rotation270:
		return d.height - 1 - panelY, panelX
	}
	return panelX, panelY
}

// offset returns where the buffer holds a pixel.
func (d *Device) offset(x, y int16) int {
	panelX, panelY := d.toPanel(x, y)
	return (int(panelY)*int(d.width) + int(panelX)) * 2
}
