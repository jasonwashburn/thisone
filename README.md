# This One

Local-only Go API that controls a Roku television so the "This One" command restarts the active YouTube video. Future clients will include a single-click web button and CLI helper.

## Status
- MVP planning underway. Implementation steps tracked in `docs/PLAN.md`.

## Roku prerequisites
- Use the Roku device's IP address (e.g. `http://192.168.x.x:8060`) for `THISONE_ROKU_BASE_URL` and manual curl requests. Router hostnames return 403.
- Enable **Settings → System → Advanced system settings → Control by mobile apps → Network access → Default** so the API can send keypresses on the LAN.

## Quick Start (future)
1. Configure Roku device IP via environment variables.
2. Run `go run ./cmd/thisone-server`. Defaults assume `THISONE_REQUEST_TIMEOUT=30s` and `THISONE_KEYPRESS_DELAY=100ms`; override via env vars to fit your device.
3. Call `POST /api/v1/thisone` from trusted LAN.

(Implementation instructions will be updated as the project evolves.)

## Manual sequence helper
Use `scripts/test-roku-sequence.sh` to experiment with left-press rewinds outside the Go server (pass `--delay 0.1` to match the default 100ms spacing):

```bash
./scripts/test-roku-sequence.sh --ip 192.168.204.233 --count 160 --delay 0.1
```

Flags allow tuning the number of `Left` keypresses, delay between them, quiet output, and dry runs. Set `ROKU_IP` (or `--ip`) to your device's IP before running. The server’s smart rewind mode uses Roku’s `/query/media-player` endpoint to read the plugin/time position (YouTube exposes it) and compute how many `Left` presses to send; configure via `THISONE_SMART_*` env vars to match your device.
