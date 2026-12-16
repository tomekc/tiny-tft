// Touch shows a button that swaps the text on every press.
package main

import (
	"image"
	"image/color"
	"time"

	"github.com/tomekc/tiny-tft/pkg/jc3248w535"

	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freesans"
)

var lines = []string{
	"Hello, world",
	"Oh! That tickles.",
	"Careful, I'm only 3.5 inches.",
	"The world is out. Try later.",
	"Do I poke your face?",
	"I could have been a toaster.",
	"Fine. One more time...",
}

var (
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	navy  = color.RGBA{B: 96, A: 255}

	button = image.Rect(160, 240, 320, 300)
)

func main() {
	if err := run(); err != nil {
		for { // repeat, so a serial monitor attached later still sees it
			println("display:", err.Error())
			time.Sleep(time.Second)
		}
	}
}

func run() error {
	display, err := jc3248w535.NewDisplay()
	if err != nil {
		return err
	}
	line := 0
	if err := draw(display, lines[line]); err != nil {
		return err
	}

	wasTouched := false
	for {
		time.Sleep(20 * time.Millisecond)
		x, y, touched, err := display.Touch()
		if err != nil {
			println("touch:", err.Error())
			continue // keep wasTouched: a failed read is not a release
		}
		if touched && !wasTouched {
			println("touch at", x, y)
			if image.Pt(int(x), int(y)).In(button) {
				line = (line + 1) % len(lines)
				if err := draw(display, lines[line]); err != nil {
					return err
				}
			}
		}
		wasTouched = touched
	}
}

func draw(display drivers.Displayer, text string) error {
	w, h := display.Size()
	for y := int16(0); y < h; y++ {
		blue := uint8(int(y) * 255 / int(h-1))
		c := color.RGBA{R: 255 - blue, B: blue, A: 255}
		for x := int16(0); x < w; x++ {
			display.SetPixel(x, y, c)
		}
	}
	center(display, &freesans.Bold18pt7b, h/2, text, white)

	for y := button.Min.Y; y < button.Max.Y; y++ {
		for x := button.Min.X; x < button.Max.X; x++ {
			display.SetPixel(int16(x), int16(y), white)
		}
	}
	center(display, &freesans.Bold12pt7b, 278, "Poke me", navy)
	return display.Display()
}

// center writes text in the middle of the line with the given baseline.
func center(display drivers.Displayer, font tinyfont.Fonter, baseline int16, text string, c color.RGBA) {
	w, _ := display.Size()
	_, textWidth := tinyfont.LineWidth(font, text)
	tinyfont.WriteLine(display, font, (w-int16(textWidth))/2, baseline, text, c)
}
