# JC3248W535 display in TinyGo

- `pkg/jc3248w535`: panel driver (AXS15231B over QSPI), 480×320 landscape. `Touch` reads one finger over I²C. It implements `drivers.Displayer`, so `tinyfont` works with it.
- `examples/hello`: white "Hello, world" over a red-to-blue gradient.
- `examples/touch`: a "Poke me" button that swaps the text. It prints touch coordinates over USB serial.

Tested build: TinyGo 0.45.0. The frame buffer is in PSRAM, so use the `esp32s3-n16r8-devkit` target.

```sh
tinygo flash -target=esp32s3-n16r8-devkit -port=/dev/cu.usbmodem11101 ./examples/touch
go test ./pkg/...
```

Do not compare arrays with `==` or `!=` in firmware code: TinyGo 0.45.0 crashes on it on this chip.

If the board stops answering over USB, hold BOOT, tap RESET, release BOOT, then flash again.

`backup/factory-flash.bin` (not tracked by git) is the board's original 16 MB flash. It may hold Wi-Fi credentials. To restore it:

```sh
esptool --port /dev/cu.usbmodem11101 write-flash 0 backup/factory-flash.bin
```
