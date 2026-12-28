#!/bin/sh
# Copy the KrewireTS browser sources from a krewire/ts checkout into embedded/.
#
# Usage (from ts/):  go generate .   or   sh ./sync.sh
# Source directory:  $KREWIRE_TS_DIR, default ../../ts/ui, that is krewire/ts
#                    cloned next to krewire/ui.
#
# Nothing in embedded/ is touched unless every source file exists and the
# copy into a staging directory succeeds. embedded/ carries changes that are
# not upstream yet (prefix-free defaults, the evaluator, fx inlining), so
# review `git diff -- embedded` before committing the result.
set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
SRC_DIR="${KREWIRE_TS_DIR:-$SCRIPT_DIR/../../ts/ui}"
DST_DIR="$SCRIPT_DIR/embedded"

fail() {
  echo "sync.sh: $1" >&2
  echo "sync.sh: embedded/ was left unchanged" >&2
  exit 1
}

for d in browser/behaviors browser/reactive/directives src/effects; do
  [ -d "$SRC_DIR/$d" ] || fail "missing $SRC_DIR/$d (set KREWIRE_TS_DIR to krewire/ts/ui)"
done
for f in browser/reactive/core.ts src/effects.ts src/runtime.ts; do
  [ -f "$SRC_DIR/$f" ] || fail "missing $SRC_DIR/$f (set KREWIRE_TS_DIR to krewire/ts/ui)"
done

STAGE="$(mktemp -d "${TMPDIR:-/tmp}/krewire-ts-sync.XXXXXX")"
trap 'rm -rf "$STAGE"' EXIT INT TERM
mkdir -p "$STAGE/behaviors" "$STAGE/reactive/directives" "$STAGE/effects"

cp "$SRC_DIR/browser/behaviors/"*.ts "$STAGE/behaviors/" || fail "copying behaviors failed"
cp "$SRC_DIR/browser/reactive/core.ts" "$STAGE/reactive/core.ts" || fail "copying reactive core failed"
cp "$SRC_DIR/browser/reactive/directives/"*.ts "$STAGE/reactive/directives/" || fail "copying directives failed"
cp "$SRC_DIR/src/effects/"*.ts "$STAGE/effects/" || fail "copying effects failed"
rm -f "$STAGE/behaviors/"*.test.ts "$STAGE/reactive/directives/"*.test.ts "$STAGE/effects/"*.test.ts
cp "$SRC_DIR/src/effects.ts" "$STAGE/effects.ts" || fail "copying effects.ts failed"
cp "$SRC_DIR/src/runtime.ts" "$STAGE/runtime.ts" || fail "copying runtime.ts failed"

if command -v git >/dev/null 2>&1 && git -C "$SRC_DIR" rev-parse --short HEAD >/dev/null 2>&1; then
  SHA="$(git -C "$SRC_DIR" rev-parse --short HEAD)"
else
  SHA="unknown"
fi
printf "source=krewire/ts\ncommit=%s\n" "$SHA" > "$STAGE/.source"

mkdir -p "$DST_DIR"
rm -rf "$DST_DIR/behaviors" "$DST_DIR/reactive" "$DST_DIR/effects"
cp -R "$STAGE/behaviors" "$STAGE/reactive" "$STAGE/effects" "$DST_DIR/"
cp "$STAGE/effects.ts" "$STAGE/runtime.ts" "$STAGE/.source" "$DST_DIR/"

echo "synced ts/embedded from krewire/ts ($SHA); review: git diff -- embedded"
