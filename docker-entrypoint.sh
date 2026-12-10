#!/bin/sh
# Starts the app in one container: migrate, then run the web server and the queue
# worker side by side. They share the SQLite file on the volume, and a Railway volume
# attaches to a single service, so both processes live here (DESIGN.md §17).
set -eu

# Railway tells the app which port to listen on through PORT.
export SERVER_PORT="${PORT:-${SERVER_PORT:-8000}}"

./app migrate --force

./app queue:work &
worker=$!
./app &
server=$!

# On Railway's stop signal, pass it on: the server drains requests and the worker
# finishes its current job, then exit cleanly.
stop() {
	kill -TERM "$server" "$worker" 2>/dev/null || true
	wait || true
	exit 0
}
trap stop TERM INT

# If either process dies, stop the other and exit non-zero, so Railway restarts the
# container (restart policy in railway.json).
while kill -0 "$server" 2>/dev/null && kill -0 "$worker" 2>/dev/null; do
	sleep 1
done
echo "docker-entrypoint: a process exited; stopping so the container restarts" >&2
kill -TERM "$server" "$worker" 2>/dev/null || true
wait || true
exit 1
