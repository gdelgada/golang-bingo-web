#!/usr/bin/env bash
# Installs a new version of the program and restarts its systemd service. If the
# new version does not work, it goes back to the previous one.
# Usage: sudo update-service.sh path/to/bingo
# It reads that file as the user who called sudo, or as READ_AS if it is set.
set -euo pipefail

target=/usr/local/bin/bingo
service=bingo
reader=${READ_AS:-${SUDO_USER:-root}}

if [ $# -ne 1 ]; then
	echo "Usage: sudo $0 path/to/bingo" >&2
	exit 2
fi
if [ "$(id -u)" -ne 0 ]; then
	echo "Run it with sudo" >&2
	exit 1
fi

# The program never runs as root, not even to ask for its version
as_nobody() { (cd / && runuser -u nobody -- timeout 10 "$@"); }

# Root never opens the file: a link in its place could expose a private one
as_reader() { runuser -u "$reader" -- "$@"; }

checksum() { sha256sum | cut -d " " -f 1; }

# Starts again if the file has changed in the meantime
finish() {
	local latest
	if latest=$(as_reader cat -- "$source" | checksum) && [ "$latest" != "$installed" ]; then
		echo "$source has changed: updating again"
		exec "$0" "$source"
	fi
	exit "$1"
}

healthy() {
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		sleep 1
		if systemctl is-active --quiet "$service" && as_nobody "$target" -healthcheck 2>/dev/null; then
			return 0
		fi
	done
	return 1
}

source=$1
if ! as_reader test -f "$source"; then
	echo "$reader cannot read $source, or it is not a file" >&2
	exit 1
fi
install -m 755 /dev/null "$target.new"
if ! as_reader cat -- "$source" >"$target.new"; then
	rm -f "$target.new"
	echo "$source cannot be read: nothing has changed" >&2
	exit 1
fi
installed=$(checksum <"$target.new")

if cmp -s "$target.new" "$target" && systemctl is-active --quiet "$service"; then
	rm -f "$target.new"
	echo "$source is already installed: nothing has changed"
	exit 0
fi

if ! version=$(as_nobody "$target.new" -version); then
	rm -f "$target.new"
	echo "$source does not run on this computer: nothing has changed" >&2
	finish 1
fi

rm -f "$target.old"
if [ -f "$target" ]; then
	cp -p "$target" "$target.old"
fi
mv "$target.new" "$target"

echo "Restarting $service with version $version"
if systemctl restart "$service" && healthy; then
	echo "Done: $service $version is running"
	finish 0
fi

echo "Version $version does not work. See: journalctl -u $service -n 50" >&2
if [ -f "$target.old" ]; then
	mv "$target.old" "$target"
	systemctl reset-failed "$service" || true
	if systemctl restart "$service" && healthy; then
		echo "The previous version is running again" >&2
	else
		echo "The previous version does not work either" >&2
	fi
fi
finish 1
