//go:build esp32s3

// Package jc3248w535 holds the wiring of the Guition JC3248W535 board:
// an ESP32-S3 with a 480x320 AXS15231B touch display.
package jc3248w535

import (
	"machine"

	"jc3248-display/pkg/axs15231b"
	"jc3248-display/pkg/qspi"
)

const (
	panelWidth  = 320
	panelHeight = 480

	pinBacklight = machine.GPIO1
	pinTouchSDA  = machine.GPIO4
	pinTouchSCL  = machine.GPIO8
)

// frame lives in external PSRAM, so the target needs the machine.psram tag.
// esp32s3qspi needs the alignment.
//
//go:section .psram
//go:align 4
var frame [panelWidth * panelHeight * 2]byte

// NewDisplay sets up the board's display and turns the backlight on.
// Call it once: there is one panel and one frame buffer.
func NewDisplay() (*axs15231b.Device, error) {
	pinBacklight.Configure(machine.PinConfig{Mode: machine.PinOutput})
	pinBacklight.Low() // stay dark until there is a valid picture

	bus, err := esp32s3qspi.New(esp32s3qspi.Config{
		Frequency: 40_000_000,
		CS:        machine.GPIO45,
		SCK:       machine.GPIO47,
		D0:        machine.GPIO21,
		D1:        machine.GPIO48,
		D2:        machine.GPIO40,
		D3:        machine.GPIO39,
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
	display, err := axs15231b.New(bus, machine.I2C0, axs15231b.Config{
		Width:  panelWidth,
		Height: panelHeight,
		Buffer: frame[:],
	})
	if err != nil {
		return nil, err
	}
	pinBacklight.High()
	return display, nil
}
