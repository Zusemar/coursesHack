#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
export GIT_TERMINAL_PROMPT=0

if [[ $(git branch --show-current) != main ]] || ! git diff --quiet HEAD --; then
    echo "Expected a clean checkout of main" >&2
    exit 1
fi

git fetch --quiet origin refs/heads/main:refs/remotes/origin/main
target=$(git rev-parse origin/main)
if [[ -n ${1:-} && $1 != "$target" ]]; then
    echo "Skipping superseded commit $1, main is now $target"
    exit 0
fi
state=$(git rev-parse --git-path itam-deployed)
if [[ -f $state && $(cat "$state") == "$target" && $(git rev-parse HEAD) == "$target" ]]; then
    exit 0
fi
git merge-base --is-ancestor HEAD "$target"

echo "Deploying $target"
compose=(docker compose --profile web)
"${compose[@]}" up -d --wait db
if [[ ! -s $state.dump || ! -f $state.pending || $(cat "$state.pending") != "$target" ]]; then
    "${compose[@]}" exec -T db sh -c 'pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$state.dump.tmp"
    test -s "$state.dump.tmp"
    mv "$state.dump.tmp" "$state.dump"
    printf '%s\n' "$target" > "$state.pending"
fi

git merge --ff-only "$target"
"${compose[@]}" up -d --build --wait db migrate api
# Caddy binds an individual file whose inode may have changed on checkout.
"${compose[@]}" up -d --no-deps --force-recreate --wait web
printf '%s\n' "$target" > "$state.tmp"
mv "$state.tmp" "$state"
echo "Deployed $target"
