#!/bin/sh
set -eu
umask 077
root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
state=${PARSER_STATE_DIR:-"$root/event-parser/.parser-state"}
case "$state" in /*) ;; *) state="$PWD/$state" ;; esac

case "$#:${1:-}" in
    0:) mode=draft ;;
    1:--auto-publish) mode=auto ;;
    2:--publish-reviewed) mode=reviewed; reviewed_dir=$2 ;;
    *) echo "Usage: $0 [--auto-publish | --publish-reviewed DIRECTORY]" >&2; exit 2 ;;
esac
. "$root/scripts/ops-runtime.sh"
runtime=native
if [ "$mode" != auto ]; then
    : "${DATABASE_URL:?Set DATABASE_URL for the migrated target database}"
fi
mkdir -p "$state"
state=$(CDPATH= cd "$state" && pwd -P)
lock="$state/update.lock"
mkdir "$lock" || { echo "Парсер уже запущен или оставил блокировку: $lock" >&2; exit 1; }
trap 'rmdir "$lock"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
status=0
set --
if [ "$mode" = reviewed ]; then
    feeds=$(CDPATH= cd "$reviewed_dir" && pwd)
    set -- -publish
else
    if [ "$mode" = auto ]; then
        prepare_runtime
        output=${PARSER_OUTPUT_DIR:-"$root/event-parser/output"}
        mkdir -p "$output"
        output=$(CDPATH= cd "$output" && pwd -P)
        set -- -publish
    else
        output=$state
    fi
    feeds=$(mktemp -d "$output/run.XXXXXXXX")
    echo "Feeds: $feeds"
    if [ "$runtime" = docker ]; then
        compose run --rm --no-deps -T --user "$(id -u):$(id -g)" \
            -v "$state:/state" -v "$feeds:/feeds" parser \
            -source all -format import -state-dir /state -output /feeds || status=1
    else
        (cd "$root/event-parser" && go run ./cmd/parser -source all -format import \
            -state-dir "$state" -output "$feeds") || status=1
    fi
fi

found=0
for source in confcal sobestech hackrus futuretoday; do
    file="$feeds/$source.json"
    if [ ! -f "$file" ]; then
        if [ "$mode" != reviewed ]; then
            echo "Нет готовой выгрузки: $source" >&2
        fi
        continue
    fi
    found=1
    echo "Import: $source"
    if [ "$runtime" = docker ]; then
        backend import-events -source "$source" -format json "$@" /dev/stdin < "$file" || status=1
    else
        backend import-events -source "$source" -format json "$@" "$file" || status=1
    fi
done
if [ "$found" = 0 ]; then echo "No feeds in $feeds" >&2; status=1; fi
backend expire-internships || status=1
if [ "$mode" = auto ]; then
    backend catalog-counts || status=1
fi
exit "$status"
