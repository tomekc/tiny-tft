# tiny-tft

TinyGo driver for the AXS15231B, a QSPI display controller with built-in touch. It supports the Guition JC3248W535 board (ESP32-S3, 480×320) out of the box.

Only the JC3248W535 has been tested, with TinyGo 0.45.0.

## Use it

```sh
go get github.com/tomekc/tiny-tft/pkg/jc3248w535
```

```go
package main

import (
	"image/color"

	"github.com/tomekc/tiny-tft/pkg/jc3248w535"
)

func main() {
	display, err := jc3248w535.NewDisplay()
	if err != nil {
		panic(err)
	}
	display.FillScreen(color.RGBA{B: 255, A: 255})
	display.Display() // drawing shows up only after this
	select {}
}
```

Build with the `esp32s3-n16r8-devkit` target, because the frame buffer is in PSRAM. Replace `PORT` with the board's serial port:

```sh
tinygo flash -target=esp32s3-n16r8-devkit -port=PORT .
```

- **Drawing:** `SetPixel`, `FillRectangle`, `FillScreen` and `DrawBitmap` change the frame buffer; `Display` sends all of it to the panel, which takes about 27 ms. The display implements `drivers.Displayer`, so `tinyfont` works with it.
- **Touch:** `Touch` reads one finger.
- **Rotation:** the board starts in landscape. `SetRotation` turns drawing and touch in 90° steps.
- **Backlight:** `jc3248w535.EnableBacklight` switches it on or off.

## Examples

Run them from a clone of this repository:

```sh
tinygo flash -target=esp32s3-n16r8-devkit -port=PORT ./examples/demo
```

- `examples/demo`: a test picture made with every drawing method. Its corner labels and letter F show whether the picture is turned, mirrored or has swapped colours.
- `examples/hello`: white "Hello, world" over a red-to-blue gradient.
- `examples/touch`: a "Poke me" button that swaps the text. It prints touch coordinates over USB serial.

## Other boards

- `pkg/axs15231b`: the controller and its touch, with no microcontroller code or pin numbers.
- `pkg/qspi`: the QSPI bus for any ESP32-S3 board, with pins as settings.
- `pkg/jc3248w535`: this board's pins, panel size and frame buffer.

To use another module:

- **ESP32-S3 with other wiring or panel size:** copy `pkg/jc3248w535` and change its values.
- **Another microcontroller:** also write a type with the one method in `axs15231b.Bus`.

## Good to know

- Flashing replaces the board's factory firmware. To be able to restore it, save the 16 MB flash first. Keep the file private, as it may hold Wi-Fi credentials:

  ```sh
  esptool --port PORT read-flash 0 0x1000000 factory-flash.bin
  esptool --port PORT verify-flash 0 factory-flash.bin
  esptool --port PORT write-flash 0 factory-flash.bin # restore
  ```

  If the long read stops with an error, read 1 MB (`0x100000`) at a time and join the files. The test board needed this.

- If the board stops answering over USB, hold BOOT, tap RESET, release BOOT, then flash again.
- Do not compare arrays with `==` or `!=` in firmware code: TinyGo 0.45.0 crashes on it on this chip.

The driver tests run on a computer, without the board: `go test ./pkg/...`

## Credits

The panel commands and touch protocol were worked out with the help of [Arduino_GFX](https://github.com/moononournation/Arduino_GFX), [JC3248W535-Driver](https://github.com/me-processware/JC3248W535-Driver), [ESPHome](https://github.com/esphome/esphome) and Espressif's [esp_lcd_axs15231b](https://components.espressif.com/components/espressif/esp_lcd_axs15231b).

## Licence

[BSD 3-Clause](LICENSE)
