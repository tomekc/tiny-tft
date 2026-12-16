// Hello draws white text over a red-to-blue vertical gradient.
package main

import (
	"image/color"
	"time"

	"github.com/tomekc/tiny-tft/pkg/jc3248w535"

	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freesans"
)

const text = "Hello, world"

func main() {
	if err := draw(); err != nil {
		for { // repeat, so a serial monitor attached later still sees it
			println("display:", err.Error())
			time.Sleep(time.Second)
		}
	}
	for {
		time.Sleep(time.Hour)
	}
}

func draw() error {
	display, err := jc3248w535.NewDisplay()
	if err != nil {
		return err
	}

	w, h := display.Size()
	for y := int16(0); y < h; y++ {
		blue := uint8(int(y) * 255 / int(h-1))
		c := color.RGBA{R: 255 - blue, B: blue, A: 255}
		for x := int16(0); x < w; x++ {
			display.SetPixel(x, y, c)
		}
	}

	font := &freesans.Bold18pt7b
	_, textWidth := tinyfont.LineWidth(font, text)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	tinyfont.WriteLine(display, font, (w-int16(textWidth))/2, h/2, text, white)
	return display.Display()
}
