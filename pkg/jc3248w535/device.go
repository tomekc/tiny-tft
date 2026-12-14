//go:build esp32s3

package jc3248w535

import (
	"device/esp"
	"image/color"
	"machine"
	"runtime/volatile"
	"time"
	"unsafe"
)

// Board wiring.
const (
	pinBacklight = machine.GPIO1
	pinCS        = machine.GPIO45
	pinSCK       = machine.GPIO47
	pinD0        = machine.GPIO21
	pinD1        = machine.GPIO48
	pinD2        = machine.GPIO40
	pinD3        = machine.GPIO39
	pinTouchSDA  = machine.GPIO4
	pinTouchSCL  = machine.GPIO8
)

// GPIO matrix outputs of SPI2 that machine.SPI does not route: D1, D3 and D2.
const (
	signalFSPIQ  = 102
	signalFSPIHD = 104
	signalFSPIWP = 105
)

// AXS15231B opcodes (first byte of a transaction) and commands.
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

// pixels lives in external PSRAM, so the target needs the machine.psram tag.
// It is aligned because writeQuad reads it as 32-bit words.
//
//go:section .psram
//go:align 4
var pixels frame

// Device is the board's touch display. It implements drivers.Displayer.
type Device struct{}

// New initializes panel and touch, clears to black and turns the backlight on.
// All devices share one panel and one frame buffer, so call it once.
func New() (*Device, error) {
	out := machine.PinConfig{Mode: machine.PinOutput}
	pinBacklight.Configure(out)
	pinBacklight.Low() // stay dark until there is a valid picture
	pinCS.Configure(out)
	pinCS.High()

	err := machine.SPI0.Configure(machine.SPIConfig{
		Frequency: 40_000_000,
		SCK:       pinSCK,
		SDO:       pinD0,
		SDI:       machine.NoPin,
		CS:        machine.NoPin, // must stay low across FIFO refills
	})
	if err != nil {
		return nil, err
	}
	err = machine.I2C0.Configure(machine.I2CConfig{
		Frequency: 400_000,
		SDA:       pinTouchSDA,
		SCL:       pinTouchSCL,
	})
	if err != nil {
		return nil, err
	}
	routeOutput(pinD1, signalFSPIQ)
	routeOutput(pinD2, signalFSPIWP)
	routeOutput(pinD3, signalFSPIHD)

	// The panel's built-in defaults cover the rest of the vendor registers.
	d := &Device{}
	d.command(cmdUnlock, 0, 0, 0, 0, 0, 0, 0x5A, 0xA5)
	d.command(0xC1, 0x33)
	d.command(cmdUnlock, 0, 0, 0, 0, 0, 0, 0, 0)
	d.command(cmdPixelFormat, 0x55) // RGB565
	d.command(cmdMADCTL, 0)         // native scan order, RGB
	d.command(cmdInvertOff)
	d.command(cmdSleepOut)
	time.Sleep(120 * time.Millisecond)
	d.command(cmdDisplayOn)
	time.Sleep(20 * time.Millisecond)

	clear(pixels[:]) // PSRAM is not zeroed at boot
	if err := d.Display(); err != nil {
		return nil, err
	}
	pinBacklight.High()
	return d, nil
}

// Size returns the landscape size in pixels.
func (d *Device) Size() (x, y int16) { return Width, Height }

// SetPixel changes the frame buffer; call Display to show it.
func (d *Device) SetPixel(x, y int16, c color.RGBA) { pixels.set(x, y, c) }

// Display sends the whole frame buffer. The panel misplaces partial rectangles
// over QSPI, so there is no partial update.
func (d *Device) Display() error {
	d.command(cmdRows, 0, 0, (panelHeight-1)>>8, (panelHeight-1)&0xFF)
	d.command(cmdColumns, 0, 0, (panelWidth-1)>>8, (panelWidth-1)&0xFF)

	pinCS.Low()
	defer pinCS.High()
	if err := machine.SPI0.Tx([]byte{opPixels, 0, cmdMemoryWrite, 0}, nil); err != nil {
		return err
	}
	writeQuad(&pixels)
	return nil
}

// Touch reports where the display is touched right now. It reads one finger.
// On an error the state is unknown, which is not the same as released.
func (d *Device) Touch() (x, y int16, touched bool, err error) {
	if err := machine.I2C0.Tx(touchAddress, touchRequest, nil); err != nil {
		return 0, 0, false, err
	}
	time.Sleep(50 * time.Microsecond) // the controller needs time to answer
	record := make([]byte, touchRecord)
	if err := machine.I2C0.Tx(touchAddress, nil, record); err != nil {
		return 0, 0, false, err
	}
	x, y, touched = decodeTouch(record)
	return x, y, touched, nil
}

// command ignores the Tx error: Tx fails only for a bus other than SPI0/SPI1.
func (d *Device) command(cmd byte, params ...byte) {
	pinCS.Low()
	machine.SPI0.Tx(append([]byte{opCommand, 0, cmd, 0}, params...), nil)
	pinCS.High()
}

// writeQuad sends f on D0-D3, refilling the 64-byte SPI FIFO by CPU.
func writeQuad(f *frame) {
	bus := esp.SPI2
	user := bus.USER.Get()
	bus.SetUSER_DOUTDIN(0) // four-line output is half-duplex only
	bus.SetUSER_USR_MISO(0)
	bus.SetUSER_FWRITE_QUAD(1)
	bus.SetMS_DLEN_MS_DATA_BITLEN(64*8 - 1)

	fifo := (*[16]volatile.Register32)(unsafe.Pointer(&bus.W0))
	words := (*[len(f) / 4]uint32)(unsafe.Pointer(f))
	for i := 0; i < len(words); i += len(fifo) {
		for j := range fifo {
			fifo[j].Set(words[i+j])
		}
		bus.SetCMD_UPDATE(1)
		for bus.GetCMD_UPDATE() != 0 {
		}
		bus.SetCMD_USR(1)
		for bus.GetCMD_USR() != 0 {
		}
	}
	bus.USER.Set(user)
}

func routeOutput(p machine.Pin, signal uint32) {
	p.Configure(machine.PinConfig{Mode: machine.PinOutput})
	sel := unsafe.Add(unsafe.Pointer(&esp.GPIO.FUNC0_OUT_SEL_CFG), uintptr(p)*4)
	(*volatile.Register32)(sel).Set(signal)
}
