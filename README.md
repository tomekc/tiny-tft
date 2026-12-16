# AXS15231B display driver in TinyGo

Runs on the Guition JC3248W535 board (480×320). The packages are split so you can reuse the driver elsewhere:

- `pkg/axs15231b`: the display controller with its touch. It has no microcontroller code or pin numbers. It implements `drivers.Displayer`, so `tinyfont` works with it. `FillRectangle`, `FillScreen` and `DrawBitmap` change the frame buffer, like `SetPixel`; `Display` shows it. `Touch` reads one finger over I²C.
- `pkg/qspi`: the QSPI bus for any ESP32-S3 board, with pins as settings.
- `pkg/jc3248w535`: this board's pins, panel size and frame buffer. `EnableBacklight` switches the backlight.
- `examples/demo`: the main example, a test picture made with every drawing method. Its corner labels and letter F show whether the picture is turned, mirrored or has swapped colours.
- `examples/hello`: white "Hello, world" over a red-to-blue gradient.
- `examples/touch`: a "Poke me" button that swaps the text. It prints touch coordinates over USB serial.

To use another module:

- **ESP32-S3 with other wiring or panel size:** copy `pkg/jc3248w535` and change its values.
- **Another microcontroller:** also write a type with the one method in `axs15231b.Bus`.

The board package starts in landscape; `SetRotation` turns the picture in 90° steps, and touch follows. Only the JC3248W535 has been tested.

Tested build: TinyGo 0.45.0. The frame buffer is in PSRAM, so use the `esp32s3-n16r8-devkit` target.

```sh
tinygo flash -target=esp32s3-n16r8-devkit -port=/dev/cu.usbmodem11101 ./examples/demo
go test ./pkg/...
```

Do not compare arrays with `==` or `!=` in firmware code: TinyGo 0.45.0 crashes on it on this chip.

If the board stops answering over USB, hold BOOT, tap RESET, release BOOT, then flash again.

`backup/factory-flash.bin` (not tracked by git) is the board's original 16 MB flash. It may hold Wi-Fi credentials. To restore it:

```sh
esptool --port /dev/cu.usbmodem11101 write-flash 0 backup/factory-flash.bin
```
