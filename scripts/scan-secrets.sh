#!/bin/sh
set -eu

command -v betterleaks >/dev/null || {
  echo 'betterleaks is not installed: https://github.com/betterleaks/betterleaks' >&2
  exit 1
}

cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
mkdir "$tmp/staged" "$tmp/unstaged"

git checkout-index --all --prefix="$tmp/staged/"

git ls-files -z --modified --others --exclude-standard >"$tmp/list"
# shellcheck disable=SC2016 # expanded by the inner sh
xargs -0 sh -c '
	dest=$1
	shift
	for f; do
		# git lists deleted files as modified.
		[ -e "$f" ] || [ -L "$f" ] || continue
		mkdir -p "$dest/$(dirname "$f")" && cp -P "$f" "$dest/$f" || exit 1
	done
' sh "$tmp/unstaged" <"$tmp/list"

cd "$tmp"
betterleaks fs staged unstaged --confidence=medium --redact --no-banner
