# This One

Local-only Go API that controls a Roku television so the "This One" command restarts the active YouTube video. Future clients will include a single-click web button and CLI helper.

## Status
- MVP planning underway. Implementation steps tracked in `docs/PLAN.md`.

## Roku prerequisites
- Use the Roku device's IP address (e.g. `http://192.168.x.x:8060`) for `THISONE_ROKU_BASE_URL` and manual curl requests. Router hostnames return 403.
- Enable **Settings → System → Advanced system settings → Control by mobile apps → Network access → Default** so the API can send keypresses on the LAN.

## Quick Start
1. Copy `.env.example` to `.env`, set `THISONE_ROKU_BASE_URL` to your Roku’s IP (include `http://` and usually port `8060`).
2. Export the env file (`source .env`) and run `go run ./cmd/thisone-server`. Defaults assume `THISONE_REQUEST_TIMEOUT=30s` and `THISONE_KEYPRESS_DELAY=100ms`; override via env vars to fit your device.
3. Hit `POST /api/v1/thisone` from a trusted LAN host to restart the current YouTube video.
4. Inspect `GET /api/v1/config` to confirm what the server is running with; startup logs also emit the config snapshot.

### API examples
```bash
# Restart current video
curl -X POST http://localhost:8080/api/v1/thisone

# Inspect runtime config
curl http://localhost:8080/api/v1/config
```

Responses follow `{"status":"ok", ...}` or return `status:error` with a message if Roku access fails/times out.

## Configuration reference
Key environment variables (all can be set in `.env`):

| Variable | Default | Description |
| --- | --- | --- |
| `THISONE_ROKU_BASE_URL` | `http://192.168.1.100:8060` | Roku ECP endpoint (use IP, not hostname). |
| `THISONE_SERVER_ADDR` | `:8080` | Address the API listens on. |
| `THISONE_REQUEST_TIMEOUT` | `30s` | Max duration for a restart request (increase if many keypresses). |
| `THISONE_KEYPRESS_DELAY` | `100ms` | Delay between Roku keypresses; lower only if device keeps up. |
| `THISONE_LEFT_PRESS_COUNT` | `160` | Fixed fallback number of `Left` presses when smart mode is off/unavailable. |
| `THISONE_SMART_REWIND_ENABLED` | `true` | Whether to call `/query/media-player` and compute presses from playback position. |
| `THISONE_SMART_REWIND_SECONDS_PER_LEFT` | `10` | Approx seconds rewound per `Left`; tune per device/build. |
| `THISONE_SMART_REWIND_MIN_PRESSES` | `5` | Clamp the minimum presses smart mode will send. |
| `THISONE_SMART_REWIND_MAX_PRESSES` | `220` | Clamp the maximum presses smart mode will send. |

Other Roku retry/backoff settings live in `.env.example` as well. Developer helpers:

- `make run` – run the server (source `.env` first or export env vars).
- `make test` / `make fmt` – standard Go test/format cycles.
- `make lint` – runs `go vet ./...` and `golangci-lint run` (install golangci-lint locally beforehand).

## Manual sequence helper
Use `scripts/test-roku-sequence.sh` to experiment with left-press rewinds outside the Go server (pass `--delay 0.1` to match the default 100ms spacing):

```bash
./scripts/test-roku-sequence.sh --ip 192.168.204.233 --count 160 --delay 0.1
```

Flags allow tuning the number of `Left` keypresses, delay between them, quiet output, and dry runs. Set `ROKU_IP` (or `--ip`) to your device's IP before running. The script prints each keypress (unless `--quiet`) and respects the same delay logic the server uses.

The server’s smart rewind mode uses Roku’s `/query/media-player` endpoint (YouTube exposes plugin metadata + playback position) to dynamically compute the number of `Left` presses; adjust the `THISONE_SMART_*` variables above to match your device.
