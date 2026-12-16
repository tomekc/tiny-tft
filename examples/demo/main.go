// Demo draws a test picture with every drawing method of the driver.
// The corner labels and the letter F show whether the picture is turned,
// mirrored or has swapped colors.
package main

import (
	"errors"
	"image/color"
	"time"

	"github.com/tomekc/tiny-tft/pkg/jc3248w535"

	"tinygo.org/x/drivers/pixel"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freesans"
)

var (
	white  = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	navy   = color.RGBA{B: 96, A: 255}
	red    = color.RGBA{R: 255, A: 255}
	green  = color.RGBA{G: 255, A: 255}
	blue   = color.RGBA{B: 255, A: 255}
	yellow = color.RGBA{R: 255, G: 255, A: 255}
)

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

	display.FillScreen(navy)
	err = errors.Join(
		display.FillRectangle(0, 0, 60, 40, red),
		display.FillRectangle(420, 0, 60, 40, green),
		display.FillRectangle(0, 280, 60, 40, blue),
		display.FillRectangle(420, 280, 60, 40, yellow),
		display.DrawBitmap(200, 110, letterF()),
	)
	if err != nil {
		return err
	}

	font := &freesans.Bold12pt7b
	tinyfont.WriteLine(display, font, 70, 28, "red", white)
	tinyfont.WriteLine(display, font, 350, 28, "green", white)
	tinyfont.WriteLine(display, font, 70, 310, "blue", white)
	tinyfont.WriteLine(display, font, 340, 310, "yellow", white)
	return display.Display()
}

// letterF returns an orange F on a white card.
func letterF() pixel.Image[pixel.RGB565BE] {
	img := pixel.NewImage[pixel.RGB565BE](80, 100)
	img.FillSolidColor(pixel.NewColor[pixel.RGB565BE](255, 255, 255))
	orange := pixel.NewColor[pixel.RGB565BE](255, 96, 0)
	for y := 10; y < 90; y++ {
		for x := 15; x < 65; x++ {
			stem := x < 30
			topBar := y < 25
			middleBar := y >= 43 && y < 58 && x < 55
			if stem || topBar || middleBar {
				img.Set(x, y, orange)
			}
		}
	}
	return img
}
