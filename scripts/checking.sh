#!/bin/sh
set -eu
umask 077
root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/ops-runtime.sh"
session=${SESSION:-}
prepare_runtime
if [ -z "$session" ]; then
    backend checkin-list
    echo 'Для выпуска укажите session ID: make checking SESSION=go-meetup-1'
    exit 0
fi
case "$session" in
    *[!a-z0-9-]*|-*|*-|*--*)
        backend checkin-list
        ops_error 'Некорректный session ID. Выберите значение из списка и запустите make checking SESSION=ID.'
        exit 1
        ;;
esac
if ! title=$(backend checkin-list "$session"); then
    backend checkin-list
    echo 'Выберите session ID из списка и повторите make checking SESSION=ID.' >&2
    exit 1
fi
out="$root/checkins"
mkdir -p "$out"
tmp=$(mktemp -d "$out/.checkin-XXXXXXXX")
remote="/tmp/${tmp##*/}.png"
cleanup() {
    if [ "$runtime" = docker ]; then
        compose exec -T api rm -f "$remote" >/dev/null 2>&1 || :
    fi
    rm -f "$tmp/card.png"
    rmdir "$tmp"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Keep the random suffix so concurrent releases cannot overwrite each other's PNGs.
stamp=$(TZ=Europe/Moscow date +%Y%m%d-%H%M%S)
png="$out/$session-$stamp-${tmp##*-}.png"
if [ "$runtime" = docker ]; then
    result=$(backend checkin-create -session "$session" -ttl 1h -output "$remote")
    compose cp "api:$remote" "$tmp/card.png"
else
    result=$(backend checkin-create -session "$session" -ttl 1h -output "$tmp/card.png")
fi
chmod 600 "$tmp/card.png"
mv "$tmp/card.png" "$png"
printf 'Занятие: %s\n%s png=%s\n' "$title" "${result% png=*}" "$png"
if [ "$(uname -s)" = Darwin ] && [ -t 1 ] && [ -z "${SSH_CONNECTION:-}" ] && [ "${ITAM_OPEN_PNG:-1}" != 0 ]; then
    open "$png" || ops_error 'Не удалось открыть PNG автоматически.'
fi
