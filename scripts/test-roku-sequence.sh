#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: test-roku-sequence.sh [--ip <address>] [--count N] [--delay SECONDS] [--quiet] [--dry-run]

Sends a sequence of Roku keypresses to approximate "This One": multiple Left presses followed by Select.

Environment variables:
  ROKU_IP      Required if --ip is not provided. Roku device IP (no hostname).
  LEFT_COUNT   Default number of Left keypresses (default: 5).
  LEFT_DELAY   Delay between Left keypresses in seconds (default: 0.3).

Options:
  --ip <addr>      Roku IP address, overrides $ROKU_IP.
  --count <N>      Number of Left presses before Select.
  --delay <secs>   Delay between Left presses (fractional ok).
  --quiet          Suppress curl output (still prints summary).
  --dry-run        Print commands without sending to Roku.
  -h, --help       Show this help.
EOF
}

ROKU_IP_ENV="${ROKU_IP:-}"
COUNT_ENV="${LEFT_COUNT:-}"
DELAY_ENV="${LEFT_DELAY:-}"
COUNT="${COUNT_ENV:-5}"
DELAY="${DELAY_ENV:-0.3}"
QUIET=0
DRY_RUN=0
IP="${ROKU_IP_ENV}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --ip)
      IP="$2"
      shift 2
      ;;
    --count)
      COUNT="$2"
      shift 2
      ;;
    --delay)
      DELAY="$2"
      shift 2
      ;;
    --quiet)
      QUIET=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac

done

if [[ -z "$IP" ]]; then
  echo "Error: Roku IP must be provided via --ip or ROKU_IP." >&2
  usage >&2
  exit 1
fi

CURL_BASE=(curl -d '')
if [[ $QUIET -eq 1 ]]; then
  CURL_BASE+=( -s -o /dev/null )
fi

send_command() {
  local key="$1"
  local url="http://${IP}:8060/keypress/${key}"
  if [[ $DRY_RUN -eq 1 ]]; then
    printf '[dry-run] %s\n' "${CURL_BASE[*]} ${url}"
    return 0
  fi
  "${CURL_BASE[@]}" "$url"
}

printf 'Sending %s Left presses to %s with %s second delay, then Select.\n' "$COUNT" "$IP" "$DELAY"

for ((i = 1; i <= COUNT; i++)); do
  printf 'Left %d/%d\n' "$i" "$COUNT"
  send_command "Left"
  if (( i < COUNT )); then
    if [[ $DRY_RUN -eq 1 ]]; then
      printf '[dry-run] sleep %s\n' "$DELAY"
    else
      sleep "$DELAY"
    fi
  fi

done

printf 'Sending Select\n'
send_command "Select"

printf 'Done.\n'
