# vrefiq-recorder

Open-source flight recorder for [Stratux](https://stratux.me/) units. Captures GDL90 broadcasts during flight and auto-uploads them to [VrefIQ](https://vrefiq.com) for post-flight debrief.

> Zero touch: pilot lands, taxis to a known WiFi network, flight syncs.

## What it does

- Runs as a `systemd` service alongside Stratux on the existing Pi.
- Listens to Stratux's local GDL90 broadcast (`127.0.0.1:4000`) — does **not** modify Stratux.
- Auto-detects flight start/end (GS > 30 kt for 15 s = start; idle > 5 min = end).
- Writes one `.gdl90` file per flight to `/var/lib/vrefiq/flights/`.
- Auto-uploads queued files when the Pi joins a known home/hangar/school WiFi.
- Pairs to a VrefIQ account via a 6-digit code; revocable from the web app.

## Install (one line)

```sh
curl -sSL https://vrefiq.com/install | sudo bash
```

Pre-alpha: not yet published. See `packaging/debian/` for the build path.

## Hardware

Designed for stock Stratux Pi 3 / Pi 4 builds.

**WiFi auto-sync — recommended setup:**

Add a ~$10 USB 2.4 GHz WiFi dongle (e.g. Edimax EW-7811Un). The dongle becomes `wlan1` (client mode, joins your home/hangar SSID); the existing `wlan0` keeps running as the Stratux access point for your iPad. No risk to the existing in-cockpit experience.

Without a second dongle, the install script falls back to `wlan0` AP+STA dual mode (works on most Pi 4s) or scheduled mode-switch (last resort).

## Pairing

1. In the VrefIQ web app: **Settings → Stratux → Connect**. App shows a 6-digit code.
2. On the Pi:

   ```sh
   vrefiq-recorder pair 123456
   ```

3. Done. Flights from now on auto-upload.

## WiFi networks

Manage known networks from the web app (push to Pi over the recorder's authenticated channel) or from the CLI:

```sh
vrefiq-recorder wifi add "Home" "wifi-password"
vrefiq-recorder wifi list
vrefiq-recorder wifi remove "Home"
```

Multiple networks supported; tried in priority order.

## Development

```sh
go version    # need Go 1.22+
go test ./...
go build -o bin/recorder ./cmd/recorder
```

## License

MIT — see [LICENSE](./LICENSE). Contributions welcome.

## Companion

Web app + analyzer: [vrefiq.com](https://vrefiq.com) (closed source).
