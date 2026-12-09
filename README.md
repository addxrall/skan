# Skan

A replacement for Brother's scanning app: a single Go binary with a browser UI.
It talks to the scanner directly over **eSCL (AirScan)**, so no Brother drivers are needed.

![Scanned pages ready to save](docs/document.jpg)

<details>
<summary>Start screen</summary>

![Start screen](docs/start.jpg)

</details>

## Download

Builds for Windows, macOS and Linux are attached to each [GitHub release](../../releases).

- **Windows:** download `Skan-windows.zip`, extract it and double-click `Skan.exe`. The first time,
  SmartScreen may say "Windows protected your PC" (the exe is not code-signed): choose *More info* → *Run anyway*.
  The firewall may ask once about network access, which scanner discovery needs.
- **macOS:** unzip `Skan-macos.zip` and move `Skan.app` to Applications. The app is not notarized, so the
  first launch is blocked: open System Settings → Privacy & Security, scroll down and click *Open Anyway*.
  Alternatively run `xattr -dr com.apple.quarantine /Applications/Skan.app` once.
- **Linux:** unpack `skan-linux-amd64.tar.gz` and run `./skan`.

Skan opens in its own window (Edge or Chrome in app mode, falling back to the default browser)
and quits when that window is closed.

## Running from the command line

```
skan                              # discovers scanners, opens the app window
skan -scanner 192.168.0.59        # add a scanner by IP if discovery misses it
skan -addr 0.0.0.0:47380 -open=false   # serve other computers on the network
```

Flags: `-addr` (default `127.0.0.1:47380`), `-scanner`, `-config`, `-open=false` (no window, keep running).
Settings live in `skan.json` in the user config folder (`%AppData%\Skan`, `~/Library/Application Support/Skan`, `~/.config/Skan`).

PDFs go to `~/Skany` by default; the folder can be changed in Settings.

## Releasing

Push a tag such as `v1.0.0`. The `release` workflow runs the tests, embeds the icon and version into
`Skan.exe` (`winres/`), builds a universal `Skan.app` (`packaging/Info.plist`) and a Linux binary,
and attaches them to a GitHub release.

## Features

- scanner discovery over mDNS (`_uscan._tcp`, `_uscans._tcp`) plus manual IP,
- source "Auto": the feeder when it holds paper, otherwise the glass; live feeder status,
- three quality modes (Document, Color, Photo) matched to the scanner's capabilities; duplex when supported,
- "Document" pages are recompressed to smaller JPEGs, other modes keep the scanner's original,
- every scan appends pages to one PDF; rotate, delete with undo, drag to reorder, preview,
- possibly blank pages (e.g. a sheet fed face down) are flagged,
- PDF assembled from the JPEGs without re-encoding.

## Brother quirks handled

- 503 while the lamp warms up,
- job `Location` with an mDNS host name the client may not resolve,
- MFC-L2802DW ignores the whole `ScanSettings` request when the XML contains whitespace between tags, so it is sent on one line,
- an empty feeder is answered with a bare HTTP 500, so the feeder state is checked first.

## Checking that a scanner speaks eSCL

```
curl http://PRINTER_IP/eSCL/ScannerCapabilities
```
XML means it works. A 404 means AirPrint/eSCL has to be enabled in the printer's web panel (Network → Protocol)
or the firmware updated.

## Development

```
go run ./cmd/fakescanner -sheets 3     # fake Brother on 127.0.0.1:9090
go run . -scanner 127.0.0.1:9090 -config /tmp/skan-dev.json
go test ./...
```
No external dependencies, Go 1.22+.

Layout: `escl/` protocol client, `discovery/` mDNS, `pdf/` PDF writer, `app.go` HTTP API, `web/` UI (embedded in the binary).

## License

MIT, see [LICENSE](LICENSE).
