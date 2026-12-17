#!/usr/bin/env bash
# Проверяет spec.lock и что testdata/update.json проходит схему UpdateRequest.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if [[ ! -f spec.lock ]]; then
  echo "spec.lock не найден" >&2
  exit 1
fi

repo=""
tag=""
sha=""
seen_repo=0
seen_tag=0
seen_sha=0
while IFS= read -r line || [[ -n "$line" ]]; do
  line="${line%$'\r'}"
  case "$line" in
    "")
      continue
      ;;
    repo=*)
      seen_repo=$((seen_repo + 1))
      repo="${line#repo=}"
      ;;
    tag=*)
      seen_tag=$((seen_tag + 1))
      tag="${line#tag=}"
      ;;
    sha=*)
      seen_sha=$((seen_sha + 1))
      sha="${line#sha=}"
      ;;
    *)
      echo "spec.lock: неизвестная строка" >&2
      exit 1
      ;;
  esac
done < spec.lock

if [[ "$seen_repo" -ne 1 || -z "$repo" ]]; then
  echo "spec.lock: нужна одна строка repo=" >&2
  exit 1
fi
case "$repo" in
  https://github.com/*) ;;
  *)
    echo "spec.lock: repo= должен быть https://github.com/..." >&2
    exit 1
    ;;
esac
if [[ "$seen_tag" -gt 1 || "$seen_sha" -gt 1 ]]; then
  echo "spec.lock: повтор tag= или sha=" >&2
  exit 1
fi
if [[ "$seen_tag" -eq 1 && "$seen_sha" -eq 1 ]]; then
  echo "spec.lock: допустим только tag= или только sha=" >&2
  exit 1
fi
if [[ "$seen_tag" -eq 0 && "$seen_sha" -eq 0 ]]; then
  echo "spec.lock: нет tag= и нет sha=" >&2
  exit 1
fi
if [[ "$seen_tag" -eq 1 && -z "$tag" ]]; then
  echo "spec.lock: пустой tag=" >&2
  exit 1
fi
if [[ "$seen_sha" -eq 1 && ${#sha} -lt 40 ]]; then
  echo "spec.lock: sha= должен быть полным" >&2
  exit 1
fi

export GIT_TERMINAL_PROMPT=0

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

resolve_expected() {
  if [[ -n "$tag" ]]; then
    local peeled
    peeled="$(git ls-remote "$repo" "refs/tags/${tag}^{}" | awk 'NR==1 { print $1 }')"
    if [[ -n "$peeled" ]]; then
      printf '%s\n' "$peeled"
      return
    fi
    git ls-remote "$repo" "refs/tags/${tag}" | awk 'NR==1 { print $1 }'
    return
  fi
  printf '%s\n' "$sha"
}

spec_dir=""
openapi_rel="docs/contracts/openapi/daas-core.yaml"
if [[ -f "$root/spec/$openapi_rel" ]]; then
  spec_dir="$root/spec"
else
  spec_dir="$tmp/spec"
  if [[ -n "$tag" ]]; then
    git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$tag" "$repo" "$spec_dir"
  else
    git init -q "$spec_dir"
    git -C "$spec_dir" remote add origin "$repo"
    git -C "$spec_dir" fetch --depth 1 origin "$sha"
    git -C "$spec_dir" checkout --detach --quiet FETCH_HEAD
  fi
fi

expected="$(resolve_expected)"
actual="$(git -C "$spec_dir" rev-parse HEAD)"
if [[ -z "$expected" || "$actual" != "$expected" ]]; then
  echo "каталог спеки ($actual) не совпадает с spec.lock ($expected)" >&2
  exit 1
fi
if [[ -n "$tag" ]]; then
  echo "spec.lock: tag=$tag commit=$actual"
else
  echo "spec.lock: sha=$actual"
fi

if ! git -C "$spec_dir" diff --exit-code -- "$openapi_rel" >/dev/null; then
  echo "рабочая копия OpenAPI в каталоге спеки изменена" >&2
  exit 1
fi

fixture="$root/testdata/update.json"
python3 - "$spec_dir/$openapi_rel" "$fixture" "$tmp/canonical.json" <<'PY'
import json
import sys
from pathlib import Path

try:
    import yaml
    from jsonschema import Draft202012Validator
except ImportError:
    print("Нужны пакеты pyyaml и jsonschema", file=sys.stderr)
    raise SystemExit(1)

openapi_path, fixture_path, canonical_path = sys.argv[1:]
with open(openapi_path, encoding="utf-8") as handle:
    document = yaml.safe_load(handle)
schemas = document.get("components", {}).get("schemas", {})
if "UpdateRequest" not in schemas or "UpdateFile" not in schemas:
    print("в OpenAPI нет компонента UpdateRequest", file=sys.stderr)
    raise SystemExit(1)

root_schema = {
    "$schema": "https://json-schema.org/draft/2020-12/schema",
    "$ref": "#/components/schemas/UpdateRequest",
    "components": {"schemas": schemas},
}
try:
    Draft202012Validator.check_schema(root_schema)
except Exception as exc:  # noqa: BLE001 - сообщение схемы должно попасть в CI
    message = getattr(exc, "message", None) or str(exc)
    print(f"схема UpdateRequest не разобрана: {message}", file=sys.stderr)
    raise SystemExit(1)

with open(fixture_path, encoding="utf-8") as handle:
    raw = handle.read()
try:
    instance = json.loads(raw)
except json.JSONDecodeError as exc:
    print(f"testdata/update.json не JSON: {exc}", file=sys.stderr)
    raise SystemExit(1)

validator = Draft202012Validator(
    root_schema,
    format_checker=Draft202012Validator.FORMAT_CHECKER,
)
errors = sorted(validator.iter_errors(instance), key=lambda item: list(item.absolute_path))
if errors:
    print("testdata/update.json не проходит схему UpdateRequest", file=sys.stderr)
    for err in errors:
        path = "/" + "/".join(str(part) for part in err.absolute_path)
        print(f"{path}: {err.message}", file=sys.stderr)
    raise SystemExit(1)

canonical = json.dumps(instance, ensure_ascii=False, indent=2) + "\n"
Path(canonical_path).write_text(canonical, encoding="utf-8")
print("testdata/update.json проходит схему UpdateRequest")
PY

if ! diff -u "$tmp/canonical.json" "$fixture"; then
  echo "testdata/update.json не канонический JSON" >&2
  exit 1
fi
echo "testdata/update.json совпал с каноническим JSON"
