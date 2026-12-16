//go:build esp32s3

// Package esp32s3qspi is a write-only QSPI bus on the ESP32-S3.
// It implements axs15231b.Bus.
package esp32s3qspi

import (
	"device/esp"
	"errors"
	"machine"
	"runtime/volatile"
	"unsafe"
)

// GPIO matrix outputs of SPI2 that machine.SPI does not route: D1, D3 and D2.
const (
	signalFSPIQ  = 102
	signalFSPIHD = 104
	signalFSPIWP = 105
)

// Config holds the clock rate and the pins, which can be any free GPIOs.
type Config struct {
	Frequency      uint32
	CS, SCK        machine.Pin
	D0, D1, D2, D3 machine.Pin
}

// Bus sends over machine.SPI0 (the SPI2 peripheral), which it needs for itself.
type Bus struct{ cs machine.Pin }

// New takes over machine.SPI0 and the configured pins.
func New(cfg Config) (*Bus, error) {
	cfg.CS.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cfg.CS.High()
	err := machine.SPI0.Configure(machine.SPIConfig{
		Frequency: cfg.Frequency,
		SCK:       cfg.SCK,
		SDO:       cfg.D0,
		SDI:       machine.NoPin,
		CS:        machine.NoPin, // must stay low across FIFO refills
	})
	if err != nil {
		return nil, err
	}
	routeOutput(cfg.D1, signalFSPIQ)
	routeOutput(cfg.D2, signalFSPIWP)
	routeOutput(cfg.D3, signalFSPIHD)
	return &Bus{cs: cfg.CS}, nil
}

// Tx sends header on D0, then data on D0-D3, with CS low throughout.
// data must be 4-byte aligned and a multiple of 4 bytes long.
func (b *Bus) Tx(header, data []byte) error {
	start := unsafe.Pointer(unsafe.SliceData(data))
	if uintptr(start)%4 != 0 || len(data)%4 != 0 {
		return errors.New("esp32s3qspi: data is not made of aligned 32-bit words")
	}
	b.cs.Low()
	defer b.cs.High()
	if err := machine.SPI0.Tx(header, nil); err != nil {
		return err
	}
	if len(data) > 0 {
		writeQuad(unsafe.Slice((*uint32)(start), len(data)/4))
	}
	return nil
}

// writeQuad sends words on D0-D3, refilling the 64-byte SPI FIFO by CPU.
func writeQuad(words []uint32) {
	bus := esp.SPI2
	user := bus.USER.Get()
	bus.SetUSER_DOUTDIN(0) // four-line output is half-duplex only
	bus.SetUSER_USR_MISO(0)
	bus.SetUSER_FWRITE_QUAD(1)

	fifo := (*[16]volatile.Register32)(unsafe.Pointer(&bus.W0))
	for len(words) > 0 {
		n := min(len(words), len(fifo))
		for i, w := range words[:n] {
			fifo[i].Set(w)
		}
		words = words[n:]
		bus.SetMS_DLEN_MS_DATA_BITLEN(uint32(n*32 - 1))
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
