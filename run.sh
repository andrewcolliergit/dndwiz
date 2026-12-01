#!/usr/bin/env bash
# Launch dndwiz with its microservices.
#
#   ./run.sh            start any service that isn't running, build and run
#                       ./dndwiz, then stop the services this script started
#   ./run.sh --keep     same, but leave the services running afterwards (keeps
#                       dnd-api's cache warm, so the next launch is instant)
#   ./run.sh start      start the services only
#   ./run.sh stop       stop the services this script started
#   ./run.sh status     show which services are running
#   ./run.sh ps         show the dndwiz and service processes (procs.sh)
#   ./run.sh paths      show where each service is expected and if it's there
#   ./run.sh watch      follow all the service logs in one stream (Ctrl+C to
#                       stop watching; the services keep running)
#
# Services and ports:
#   dice-roller-micro  5555
#   pdf-out            5556
#   dnd-api            5557  (2024 rules)
#   timestamp-micro    5560
#
# WHERE THE SERVICES LIVE
#   Set the four folders in run.env next to this script (copy
#   run.env.example; run.env is git-ignored, so your paths stay yours):
#
#     DICE_DIR=~/git/dice-roller-micro
#     PDF_DIR=~/git/pdf-out
#     API_DIR=~/git/dnd-api
#     TIME_DIR=~/git/timestamp-micro
#
#   An environment variable of the same name overrides run.env for one run,
#   e.g. API_DIR=~/other/dnd-api ./run.sh. With neither, each defaults to a
#   folder next to this repo. Logs and pid files go in .run/.

set -u

ROOT="$(cd "$(dirname "$0")" && pwd)"
PARENT="$(dirname "$ROOT")"
CONFIG="$ROOT/run.env"
RUN_DIR="$ROOT/.run"

# Environment variables win over run.env, so remember them before loading it.
ENV_DICE_DIR="${DICE_DIR:-}"
ENV_PDF_DIR="${PDF_DIR:-}"
ENV_API_DIR="${API_DIR:-}"
ENV_TIME_DIR="${TIME_DIR:-}"
DICE_DIR="" PDF_DIR="" API_DIR="" TIME_DIR=""
if [ -f "$CONFIG" ]; then
	# shellcheck source=/dev/null
	. "$CONFIG"
fi
FILE_DICE_DIR="$DICE_DIR" FILE_PDF_DIR="$PDF_DIR" FILE_API_DIR="$API_DIR" FILE_TIME_DIR="$TIME_DIR"

# expand turns a leading ~ into the home folder, since run.env values are
# often written quoted, where the shell wouldn't expand it.
expand() {
	case "$1" in
	"~") echo "$HOME" ;;
	"~/"*) echo "$HOME/${1#\~/}" ;;
	*) echo "$1" ;;
	esac
}

# resolve picks a service folder: environment, then run.env, then default.
resolve() {
	local env="$1" file="$2" default="$3"
	if [ -n "$env" ]; then
		expand "$env"
	elif [ -n "$file" ]; then
		expand "$file"
	else
		echo "$default"
	fi
}
DICE_DIR="$(resolve "$ENV_DICE_DIR" "$FILE_DICE_DIR" "$PARENT/dice-roller-micro")"
PDF_DIR="$(resolve "$ENV_PDF_DIR" "$FILE_PDF_DIR" "$PARENT/pdf-out")"
API_DIR="$(resolve "$ENV_API_DIR" "$FILE_API_DIR" "$PARENT/dnd-api")"
TIME_DIR="$(resolve "$ENV_TIME_DIR" "$FILE_TIME_DIR" "$PARENT/timestamp-micro")"

NAMES="dice pdf api time"

port_of() {
	case "$1" in
	dice) echo 5555 ;;
	pdf) echo 5556 ;;
	api) echo 5557 ;;
	time) echo 5560 ;;
	esac
}

label_of() {
	case "$1" in
	dice) echo "dice-roller-micro" ;;
	pdf) echo "pdf-out" ;;
	api) echo "dnd-api" ;;
	time) echo "timestamp-micro" ;;
	esac
}

dir_of() {
	case "$1" in
	dice) echo "$DICE_DIR" ;;
	pdf) echo "$PDF_DIR" ;;
	api) echo "$API_DIR" ;;
	time) echo "$TIME_DIR" ;;
	esac
}

var_of() {
	case "$1" in
	dice) echo DICE_DIR ;;
	pdf) echo PDF_DIR ;;
	api) echo API_DIR ;;
	time) echo TIME_DIR ;;
	esac
}

# source_of says where a service's folder setting came from.
source_of() {
	local env file
	case "$1" in
	dice) env="$ENV_DICE_DIR" file="$FILE_DICE_DIR" ;;
	pdf) env="$ENV_PDF_DIR" file="$FILE_PDF_DIR" ;;
	api) env="$ENV_API_DIR" file="$FILE_API_DIR" ;;
	time) env="$ENV_TIME_DIR" file="$FILE_TIME_DIR" ;;
	esac
	if [ -n "$env" ]; then
		echo "environment variable"
	elif [ -n "$file" ]; then
		echo "run.env"
	else
		echo "default, next to dndwiz"
	fi
}

# entry is the file that shows the service is really in its folder.
entry_of() {
	case "$1" in
	dice) echo "dice_roller.py" ;;
	pdf) echo "server.py" ;;
	api) echo "dnd_service.py" ;;
	time) echo "timestamp.py" ;;
	esac
}

# not_found explains how to point run.sh at a service it can't find.
not_found() {
	local name="$1"
	echo "  $(label_of "$name"): not found in $(dir_of "$name")" >&2
	echo "    Set $(var_of "$name") in run.env to its folder (see run.env.example)," >&2
	echo "    or run ./run.sh paths to check all four." >&2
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
		[ -f "$DICE_DIR/dice_roller.py" ] || { not_found dice; return 1; }
		(cd "$DICE_DIR" && exec python3 -u dice_roller.py) >"$log" 2>&1 &
		;;
	pdf)
		[ -f "$PDF_DIR/server.py" ] || { not_found pdf; return 1; }
		[ -x "$PDF_DIR/.venv/bin/python" ] || { echo "  pdf-out: no .venv in $PDF_DIR yet; set it up as its README says" >&2; return 1; }
		(cd "$PDF_DIR" && exec .venv/bin/python -u server.py --bind 'tcp://*:5556') >"$log" 2>&1 &
		;;
	api)
		[ -f "$API_DIR/dnd_service.py" ] || { not_found api; return 1; }
		(cd "$API_DIR" && ZMQ_BIND='tcp://*:5557' DND_API_VERSION=2024 exec python3 -u dnd_service.py) >"$log" 2>&1 &
		;;
	time)
		[ -f "$TIME_DIR/timestamp.py" ] || { not_found time; return 1; }
		(cd "$TIME_DIR" && exec python3 -u timestamp.py) >"$log" 2>&1 &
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

paths() {
	local name dir found
	if [ -f "$CONFIG" ]; then
		echo "Config: run.env"
	else
		echo "Config: no run.env (copy run.env.example to set your paths)"
	fi
	for name in $NAMES; do
		dir="$(dir_of "$name")"
		found="found"
		[ -f "$dir/$(entry_of "$name")" ] || found="NOT FOUND"
		printf "  %-18s %s\n  %-18s %s, from %s\n" "$(label_of "$name")" "$dir" "" "$found" "$(source_of "$name")"
	done
}

# watch follows every service log at once, tagging each line with its
# service. It shows the last few lines of each log first, then new lines as
# they arrive. Logs are cleared when run.sh restarts a service; watch keeps
# following the new log.
watch_logs() {
	mkdir -p "$RUN_DIR"
	local name tag color reset="" bold=""
	if [ -t 1 ]; then
		reset=$'\033[0m'
		bold=$'\033[1m'
	fi

	echo "${bold}Watching service logs in .run/ (Ctrl+C to stop; the services keep running)${reset}"
	for name in $NAMES; do
		listening "$(port_of "$name")" && owned "$name" && continue
		if listening "$(port_of "$name")"; then
			echo "  note: $(label_of "$name") was started outside run.sh, so its log isn't here"
		else
			echo "  note: $(label_of "$name") isn't running yet; its lines appear once ./run.sh starts it"
		fi
	done
	echo

	for name in $NAMES; do
		touch "$RUN_DIR/$name.log" # so tail can follow a log that doesn't exist yet
		case "$name" in
		dice) tag="dice" color=$'\033[36m' ;; # cyan
		pdf) tag="pdf " color=$'\033[35m' ;;  # magenta
		api) tag="api " color=$'\033[33m' ;;  # yellow
		time) tag="time" color=$'\033[32m' ;; # green
		esac
		[ -t 1 ] || color=""
		# -F keeps following when the log is cleared or recreated.
		tail -n 5 -F "$RUN_DIR/$name.log" 2>/dev/null |
			awk -v tag="$color[$tag]$reset " '{ print tag $0; fflush() }' &
	done
	# A script's background jobs ignore Ctrl+C, so on Ctrl+C (or a kill) stop
	# the whole group ourselves: every tail and awk, then this script.
	trap 'trap - INT TERM; echo; kill 0 2>/dev/null; exit 0' INT TERM
	wait
}

case "${1:-}" in
start) start_all ;;
paths) paths ;;
watch) watch_logs ;;
stop) stop_all ;;
status) status ;;
ps) exec "$ROOT/procs.sh" ;;
"" | --keep)
	keep="${1:-}"
	start_all
	if [ "$keep" != "--keep" ]; then
		trap 'echo; stop_all' EXIT
	fi
	# Build first so the app runs as ./dndwiz, a process of its own that
	# procs.sh can find by name. go build is quick when nothing changed.
	echo "Building dndwiz..."
	(cd "$ROOT" && go build -o dndwiz .) || exit 1
	echo "Starting dndwiz..."
	"$ROOT/dndwiz"
	;;
-h | --help | help) awk 'NR > 1 && /^#/ { sub(/^# ?/, ""); print; next } NR > 1 { exit }' "$0" ;;
*)
	echo "unknown command: $1 (try ./run.sh --help)" >&2
	exit 2
	;;
esac
