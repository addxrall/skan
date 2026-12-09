# Skan

A replacement for Brother's scanning app: a single Go binary with a browser UI.
It talks to the scanner directly over **eSCL (AirScan)**, so no Brother drivers are needed.

## Running

```
skan                              # discovers scanners, opens http://127.0.0.1:8080
skan -scanner 192.168.0.59        # add a scanner by IP if discovery misses it
skan -addr 0.0.0.0:8080           # allow other computers on the network
```

Flags: `-addr`, `-scanner`, `-config` (default `skan.json`), `-open=false` (don't open the browser).

PDFs go to `~/Skany` by default. The folder can be changed in Settings (stored as `outputDir` in `skan.json`).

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
go run . -scanner 127.0.0.1:9090
go test ./...
```
No external dependencies, Go 1.22+.

Layout: `escl/` protocol client, `discovery/` mDNS, `pdf/` PDF writer, `app.go` HTTP API, `web/` UI (embedded in the binary).
