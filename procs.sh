#!/usr/bin/env bash
# Show the processes that make up dndwiz: the app itself and each service,
# found by the port it listens on. Each has its own PID.
#
#   ./procs.sh          (or ./run.sh ps)
#
# Exits 0 when everything is running, 1 when something isn't.
# Ports follow the DNDWIZ_*_ADDR settings, like the app does.

set -u

port_of() { # addr default -> port
	local addr="${1:-}"
	if [ -n "$addr" ]; then echo "${addr##*:}"; else echo "$2"; fi
}

SERVICES="dice-roller-micro:$(port_of "${DNDWIZ_DICE_ADDR:-}" 5555)
pdf-out:$(port_of "${DNDWIZ_PDF_ADDR:-}" 5556)
dnd-api:$(port_of "${DNDWIZ_API_ADDR:-}" 5557)
timestamp-micro:$(port_of "${DNDWIZ_TIME_ADDR:-}" 5560)"

missing=0
fmt="%-18s %-6s %7s %7s %11s  %s\n"
printf "$fmt" NAME PORT PID PPID ELAPSED COMMAND

row() { # name port pid
	local info
	info="$(ps -o ppid=,etime=,command= -p "$3" 2>/dev/null)" || return
	# shellcheck disable=SC2086
	set -- "$1" "$2" "$3" $info
	local name="$1" port="$2" pid="$3" ppid="$4" etime="$5"
	shift 5
	printf "$fmt" "$name" "$port" "$pid" "$ppid" "$etime" "$*"
}

pids="$(pgrep -x dndwiz)"
if [ -n "$pids" ]; then
	for pid in $pids; do row dndwiz - "$pid"; done
else
	printf "$fmt" dndwiz - - - - "not running"
	missing=1
fi

for entry in $SERVICES; do
	name="${entry%%:*}" port="${entry##*:}"
	pid="$(lsof -nP -ti "tcp:$port" -sTCP:LISTEN 2>/dev/null | head -1)"
	if [ -n "$pid" ]; then
		row "$name" "$port" "$pid"
	else
		printf "$fmt" "$name" "$port" - - - "not running"
		missing=1
	fi
done

exit "$missing"
