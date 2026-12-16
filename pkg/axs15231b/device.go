// Package axs15231b drives the AXS15231B, a QSPI display controller with
// built-in I2C touch. It does not depend on a microcontroller or on wiring.
package axs15231b

import (
	"errors"
	"image/color"
	"time"

	"tinygo.org/x/drivers"
)

// Opcodes (first byte of a transaction) and commands.
const (
	opCommand = 0x02 // parameters follow on one line
	opPixels  = 0x32 // pixels follow on four lines

	cmdSleepOut    = 0x11
	cmdInvertOff   = 0x20
	cmdDisplayOn   = 0x29
	cmdColumns     = 0x2A
	cmdRows        = 0x2B
	cmdMemoryWrite = 0x2C
	cmdMADCTL      = 0x36
	cmdPixelFormat = 0x3A
	cmdUnlock      = 0xBB
)

// initSequence leaves the other vendor registers at their built-in defaults.
var initSequence = []struct {
	cmd    byte
	params []byte
	wait   time.Duration
}{
	{cmd: cmdUnlock, params: []byte{0, 0, 0, 0, 0, 0, 0x5A, 0xA5}},
	{cmd: 0xC1, params: []byte{0x33}},
	{cmd: cmdUnlock, params: []byte{0, 0, 0, 0, 0, 0, 0, 0}},
	{cmd: cmdPixelFormat, params: []byte{0x55}}, // RGB565
	{cmd: cmdMADCTL, params: []byte{0}},         // native scan order, RGB
	{cmd: cmdInvertOff},
	{cmd: cmdSleepOut, wait: 120 * time.Millisecond},
	{cmd: cmdDisplayOn, wait: 20 * time.Millisecond},
}

// Bus is the QSPI connection to the controller.
type Bus interface {
	// Tx sends header on D0 alone, then data on D0-D3, most significant bit
	// first. Chip select stays low from start to end. data may be empty.
	Tx(header, data []byte) error
}

// Config describes the panel behind the controller.
type Config struct {
	// Width and Height are the panel's own size, which is portrait.
	// The driver shows landscape, so Size returns them swapped.
	Width, Height int16

	// Buffer holds one frame: Width*Height*2 bytes. The caller allocates it
	// because it may need special memory or alignment for the Bus.
	Buffer []byte
}

// Device is a display with touch. It implements drivers.Displayer.
type Device struct {
	bus    Bus
	touch  drivers.I2C
	width  int16 // portrait, as the panel scans
	height int16
	buffer []byte // RGB565 in panel scan order, high byte first
}

// New initializes the controller and clears the panel to black. Both buses
// must be configured already. touch may be nil if Touch is never called.
// Keep the backlight off until New returns, to hide the panel's random content.
func New(bus Bus, touch drivers.I2C, cfg Config) (*Device, error) {
	if cfg.Width <= 0 || cfg.Height <= 0 || len(cfg.Buffer) != int(cfg.Width)*int(cfg.Height)*2 {
		return nil, errors.New("axs15231b: buffer must be Width*Height*2 bytes")
	}
	d := &Device{bus: bus, touch: touch, width: cfg.Width, height: cfg.Height, buffer: cfg.Buffer}
	for _, c := range initSequence {
		if err := d.command(c.cmd, c.params...); err != nil {
			return nil, err
		}
		time.Sleep(c.wait)
	}
	clear(d.buffer)
	if err := d.Display(); err != nil {
		return nil, err
	}
	return d, nil
}

// Size returns the landscape size in pixels.
func (d *Device) Size() (x, y int16) { return d.height, d.width }

// SetPixel changes the frame buffer; call Display to show it.
func (d *Device) SetPixel(x, y int16, c color.RGBA) {
	if x < 0 || y < 0 || x >= d.height || y >= d.width {
		return
	}
	i := d.offset(x, y)
	d.buffer[i], d.buffer[i+1] = rgb565(c)
}

// offset returns where the buffer holds a pixel.
// Rotate here: the panel cannot swap its axes reliably over QSPI.
func (d *Device) offset(x, y int16) int {
	return (int(x)*int(d.width) + int(d.width-1-y)) * 2
}

func rgb565(c color.RGBA) (hi, lo byte) {
	return c.R&0xF8 | c.G>>5, c.G<<3&0xE0 | c.B>>3
}

// Display sends the whole frame buffer. The panel misplaces partial rectangles
// over QSPI, so there is no partial update.
func (d *Device) Display() error {
	if err := d.command(cmdRows, 0, 0, byte((d.height-1)>>8), byte(d.height-1)); err != nil {
		return err
	}
	if err := d.command(cmdColumns, 0, 0, byte((d.width-1)>>8), byte(d.width-1)); err != nil {
		return err
	}
	return d.bus.Tx([]byte{opPixels, 0, cmdMemoryWrite, 0}, d.buffer)
}

func (d *Device) command(cmd byte, params ...byte) error {
	return d.bus.Tx(append([]byte{opCommand, 0, cmd, 0}, params...), nil)
}
