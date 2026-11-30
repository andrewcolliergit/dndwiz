#!/usr/bin/env bash
# Launch dndwiz with its microservices.
#
#   ./run.sh            start any service that isn't running, run dndwiz, then
#                       stop the services this script started
#   ./run.sh --keep     same, but leave the services running afterwards (keeps
#                       dnd-api's cache warm, so the next launch is instant)
#   ./run.sh start      start the services only
#   ./run.sh stop       stop the services this script started
#   ./run.sh status     show which services are running
#
# Services and ports:
#   dice-roller-micro  5555
#   pdf-out            5556
#   dnd-api            5557  (2024 rules)
#
# The service folders default to siblings of this repo. Override them with
# DICE_DIR, PDF_DIR, and API_DIR. Logs and pid files go in .run/.

set -u

ROOT="$(cd "$(dirname "$0")" && pwd)"
PARENT="$(dirname "$ROOT")"
DICE_DIR="${DICE_DIR:-$PARENT/dice-roller-micro}"
PDF_DIR="${PDF_DIR:-$PARENT/pdf-out}"
API_DIR="${API_DIR:-$PARENT/dnd-api}"
RUN_DIR="$ROOT/.run"

NAMES="dice pdf api"

port_of() {
	case "$1" in
	dice) echo 5555 ;;
	pdf) echo 5556 ;;
	api) echo 5557 ;;
	esac
}

label_of() {
	case "$1" in
	dice) echo "dice-roller-micro" ;;
	pdf) echo "pdf-out" ;;
	api) echo "dnd-api" ;;
	esac
}

listening() { lsof -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }

pid_file() { echo "$RUN_DIR/$1.pid"; }

# owned reports whether this script started the service (and it's still alive).
owned() {
	local f
	f="$(pid_file "$1")"
	[ -f "$f" ] && kill -0 "$(cat "$f")" 2>/dev/null
}

# launch starts one service in the background, in its own process group so
# Ctrl+C in dndwiz doesn't reach it and it can be stopped cleanly later.
launch() {
	local name="$1" port log
	port="$(port_of "$name")"
	log="$RUN_DIR/$name.log"

	if listening "$port"; then
		echo "  $(label_of "$name"): already running on port $port"
		return 0
	fi

	case "$name" in
	dice)
		[ -f "$DICE_DIR/dice_roller.py" ] || { echo "  dice-roller-micro: not found in $DICE_DIR" >&2; return 1; }
		(cd "$DICE_DIR" && exec python3 -u dice_roller.py) >"$log" 2>&1 &
		;;
	pdf)
		[ -x "$PDF_DIR/.venv/bin/python" ] || { echo "  pdf-out: no .venv in $PDF_DIR (see its README)" >&2; return 1; }
		(cd "$PDF_DIR" && exec .venv/bin/python -u server.py --bind 'tcp://*:5556') >"$log" 2>&1 &
		;;
	api)
		[ -f "$API_DIR/dnd_service.py" ] || { echo "  dnd-api: not found in $API_DIR" >&2; return 1; }
		(cd "$API_DIR" && ZMQ_BIND='tcp://*:5557' DND_API_VERSION=2024 exec python3 -u dnd_service.py) >"$log" 2>&1 &
		;;
	esac
	echo $! >"$(pid_file "$name")"

	# Wait up to 10 seconds for it to listen.
	local i
	for i in $(seq 40); do
		if listening "$port"; then
			echo "  $(label_of "$name"): started on port $port (log: .run/$name.log)"
			return 0
		fi
		if ! owned "$name"; then
			break
		fi
		sleep 0.25
	done
	echo "  $(label_of "$name"): failed to start; last lines of .run/$name.log:" >&2
	tail -5 "$log" | sed 's/^/    /' >&2
	rm -f "$(pid_file "$name")"
	return 1
}

# stop_one stops a service this script started: Ctrl+C first, so it logs and
# shuts down cleanly, then a plain kill if it hasn't exited in 3 seconds.
stop_one() {
	local name="$1" pid i
	owned "$name" || { rm -f "$(pid_file "$name")"; return 0; }
	pid="$(cat "$(pid_file "$name")")"
	kill -INT "$pid" 2>/dev/null
	for i in $(seq 12); do
		kill -0 "$pid" 2>/dev/null || break
		sleep 0.25
	done
	kill -0 "$pid" 2>/dev/null && kill "$pid" 2>/dev/null
	rm -f "$(pid_file "$name")"
	echo "  $(label_of "$name"): stopped"
}

start_all() {
	mkdir -p "$RUN_DIR"
	set -m # background jobs get their own process groups
	echo "Starting services:"
	local name
	for name in $NAMES; do
		launch "$name" || echo "  (dndwiz will work without it, using local fallbacks where it can)"
	done
	set +m
}

stop_all() {
	echo "Stopping services:"
	local name any=0
	for name in $NAMES; do
		if owned "$name"; then
			stop_one "$name"
			any=1
		fi
	done
	[ "$any" = 1 ] || echo "  none were started by run.sh"
}

status() {
	local name port state
	for name in $NAMES; do
		port="$(port_of "$name")"
		if listening "$port"; then
			state="running"
			owned "$name" && state="running (started by run.sh)"
		else
			state="not running"
		fi
		printf "  %-18s port %s  %s\n" "$(label_of "$name")" "$port" "$state"
	done
}

case "${1:-}" in
start) start_all ;;
stop) stop_all ;;
status) status ;;
"" | --keep)
	keep="${1:-}"
	start_all
	if [ "$keep" != "--keep" ]; then
		trap 'echo; stop_all' EXIT
	fi
	echo "Starting dndwiz..."
	(cd "$ROOT" && go run .)
	;;
-h | --help | help) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//' ;;
*)
	echo "unknown command: $1 (try ./run.sh --help)" >&2
	exit 2
	;;
esac
