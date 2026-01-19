# This One

Local-only Go API that controls a Roku television so the "This One" command restarts the active YouTube video. Future clients will include a single-click web button and CLI helper.

## Status
- MVP planning underway. Implementation steps tracked in `docs/PLAN.md`.

## Quick Start (future)
1. Configure Roku device IP via environment variables.
2. Run `go run ./cmd/thisone-server`.
3. Call `POST /api/v1/thisone` from trusted LAN.

(Implementation instructions will be updated as the project evolves.)
