# tiny_aic8800

Wi-Fi for TinyGo programs without an operating system, over an AIC8800DC on
USB. Made for the Luckfox Lyra Zero W (RK3506), with TinyGo 0.45.0. It is not
an official AICSemi or Luckfox project.

**Status:** connects to networks with WPA2 or without a password, and Go's `net`
and `net/http` work: TCP, UDP and DNS on IPv4. On the board, joining takes about
a second and downloads run at about 500 KB/s.

Not supported: WPA3, networks for companies with a user name, TLS (so no https),
Bluetooth, and being an access point. The radio uses 802.11n on 20 MHz.
Networks without a password haven't been tried on the board, nor has staying
connected for hours.

## Use it

    aic8800.UseAntenna(aic8800.Onboard) // or Connector
    h, err := usb.Open()
    devices, err := h.Devices()
    chip, err := aic8800.Open(devices)
    info, err := chip.Start(aic8800.Firmware{
        Patch: firmware.Patch, PatchTable: firmware.PatchTable, Calibration: firmware.Calibration,
    })
    link, err := wifinet.New(chip, info.Address, "my-board")
    err = link.Join("My network", "my password")
    // From here on, net.Dial and http.Get work.

When the connection is lost, `link.Status` says so, open TCP connections fail,
and the program has to call `Join` again.

| Folder | Contents |
| --- | --- |
| `.` | the driver: firmware, radio, scan, login, Ethernet frames |
| `wifinet` | the internet on top, with [lneto](https://github.com/soypat/lneto) |
| `firmware` | puts AICSemi's firmware into programs |

## How fast it is

Measured on the Lyra Zero W:

| | |
| --- | --- |
| Joining a network with WPA2 | about 1 second |
| Downloading | about 500 KB/s |

The driver polls the USB port, and the radio uses 802.11n on 20 MHz.

The weather app [tinyweather](https://github.com/tinywidget/tinyweather) gets its
forecasts with this driver.

## Build

The TinyGo port and the USB host come from
[tinygo_rk3506](https://github.com/tinywidget/tinygo_rk3506), which has to be next
to this folder:

    git clone https://github.com/tinywidget/tinygo_rk3506
    git clone https://github.com/tinywidget/tiny_aic8800
    cd tiny_aic8800

First download the firmware, which isn't in this repository because its license
terms aren't clear:

    tools/firmware.sh

Then build with that repository's script, and run as its README says:

    ../tinygo_rk3506/tools/build.sh rk3506 cmd/wifiscan

- `cmd/wifitest` reads the chip's ID
- `cmd/wifistart` starts the chip several times
- `cmd/wifiscan` lists the networks that each antenna hears
- `cmd/wificonnect` connects to the network in `cmd/wificonnect/network.txt`
  (lines `name=` and `password=`, ignored by git) and fetches pages from the
  internet. The password is then also in the program that this builds

`go test . ./wifinet` runs on a PC, with a pretend chip and network.

## License

GPL, version 2 only (see `LICENSE`), because the driver is based on AICSemi's
Linux driver. Programs that contain it are under the GPL too.
