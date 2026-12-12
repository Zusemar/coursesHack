#!/bin/sh
set -eu
umask 077
: "${DATABASE_URL:?Set DATABASE_URL for the migrated target database}"
root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
state=${PARSER_STATE_DIR:-"$root/event-parser/.parser-state"}
case "$state" in /*) ;; *) state="$PWD/$state" ;; esac
mkdir -p "$state"
lock="$state/update.lock"
mkdir "$lock" || { echo "Check catalog update lock: $lock" >&2; exit 1; }
trap 'rmdir "$lock"' EXIT

backend() { (cd "$root/backend" && go run . "$@"); }
status=0
case "$#:${1:-}" in
  0:)
    feeds=$(mktemp -d "$state/run.XXXXXXXX")
    echo "Feeds: $feeds"
    # Only atomically completed files from this run are eligible.
    (cd "$root/event-parser" && go run ./cmd/parser -source all -format import \
      -state-dir "$state" -output "$feeds") || status=1
    set --
    ;;
  2:--publish-reviewed)
    feeds=$(CDPATH= cd "$2" && pwd)
    set -- -publish
    ;;
  *) echo "Usage: $0 [--publish-reviewed DIRECTORY]" >&2; exit 2 ;;
esac

found=0
for source in confcal sobestech hackrus futuretoday; do
  file="$feeds/$source.json"
  [ -f "$file" ] || continue
  found=1
  echo "Import: $source"
  backend import-events -source "$source" -format json "$@" "$file" || status=1
done
if [ "$found" = 0 ]; then echo "No feeds in $feeds" >&2; status=1; fi
backend expire-internships || status=1
exit "$status"
