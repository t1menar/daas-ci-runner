#!/usr/bin/env bash
# Unit-тесты и порог 80% statements для пакетов internal.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

threshold=80

go test -count=1 ./...

list="$(go list ./internal/... 2>/dev/null || true)"
scoped=""
for pkg in $list; do
  scoped="$scoped $pkg"
done
scoped="${scoped# }"

if [[ -z "$scoped" ]]; then
  echo "пакетов в зоне покрытия: 0"
  echo "порог statements: ${threshold}% (internal)"
  echo "зона пустая, порог не нарушен"
  exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
# shellcheck disable=SC2086
go test -count=1 -coverprofile="$tmp/coverage.out" $scoped
pct="$(go tool cover -func="$tmp/coverage.out" | awk '/^total:/ { print $3 }')"
python3 - "$pct" "$threshold" <<'PY'
import sys

raw = sys.argv[1].strip().rstrip("%")
threshold = float(sys.argv[2])
if not raw:
    print("не удалось прочитать процент покрытия", file=sys.stderr)
    raise SystemExit(1)
pct = float(raw)
print("statements %.1f%%, порог %.0f%%" % (pct, threshold))
if pct + 1e-9 < threshold:
    raise SystemExit(1)
PY
