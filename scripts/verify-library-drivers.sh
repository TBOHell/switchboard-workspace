#!/usr/bin/env bash
# Run candidate correctness checks without editing the workspace's Go module.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
flags=()
kit=""
storage="$root"
case "${1:-}" in
  --build-kit)
    kit="$(realpath -m -- "${2:?provide a new directory for the offline kit}")"
    mkdir -m 700 -- "$kit"
    install -m 700 "$root/scripts/run-latitude-trials.sh" "$kit/run.sh"
    mkdir -p "$kit/internal/core" "$kit/tests/fixtures/schemas/valid"
    cp "$root/tests/fixtures/schemas/valid/project-manifest-assets.json" "$kit/tests/fixtures/schemas/valid/"
    go version >"$kit/versions.txt"
    cd "$root"
    CGO_ENABLED=0 go test -c -trimpath -ldflags "-s -w" -o "$kit/core-test" ./internal/core
    CGO_ENABLED=0 go test -c -trimpath -ldflags "-s -w" -o "$kit/knowledge-test" ./internal/knowledge ;;
  --race) flags=(-race) ;;
  --latitude)
    model="$(cat /sys/class/dmi/id/product_name)"
    if [[ "$model" != "Latitude 7420" ]]; then
      echo "Latitude 7420 benchmark refused on $model. Use --workload for development trials." >&2
      exit 1
    fi
    storage="$(realpath -e -- "${2:?provide an existing directory on the installation filesystem}")"
    fs="$(stat -f -c %T -- "$storage")"
    case "$fs" in
      tmpfs|ramfs|nfs*|cifs*|smb*)
        echo "Choose local persistent storage for the benchmark ($fs detected)." >&2
        exit 1 ;;
    esac
    printf 'Machine %s, filesystem %s, kernel %s\n' "$model" "$fs" "$(uname -r)"
    uptime
    export SB_DRIVER_WORKLOAD=1 ;;
  --workload) export SB_DRIVER_WORKLOAD=1 ;;
  "") ;;
  *) echo "Usage: $0 [--build-kit NEW_DIRECTORY | --race | --workload | --latitude DIRECTORY]" >&2; exit 2 ;;
esac
# Keep module copies and compiler output out of the source tree. Only
# disposable test data needs to reside on the selected storage device.
trial="$(mktemp -d)"
trap 'rm -rf "$trial"' EXIT
data="$(mktemp -d "$storage/.sqlite-trial.XXXXXXXX")"
trap 'rm -rf "$data" "$trial"' EXIT
export GOTMPDIR="$trial" TMPDIR="$data"
export GOWORK=off

result=0
go version
for candidate in github.com/mattn/go-sqlite3@v1.14.55 modernc.org/sqlite@v1.64.0; do
  driver="${candidate%@*}"
  echo "Testing $driver"
  work="$trial/${driver##*/}"
  mkdir -p "$work/internal"
  cp "$root/go.mod" "$root/go.sum" "$work/"
  cp -R "$root"/{internal,policy,schemas} "$work/"
  mkdir -p "$work/tests/fixtures/schemas/valid"
  cp "$root/tests/fixtures/schemas/valid/project-manifest-assets.json" "$work/tests/fixtures/schemas/valid/"
  cd "$work"
  for package in library sqlitestore core; do
    printf 'package %s\nimport _ "%s"\n' "$package" "$driver" > "internal/$package/candidate_test.go"
  done
  if [[ "$driver" == github.com/mattn/* || "${1:-}" == --race ]]; then
    export CGO_ENABLED=1
  else
    export CGO_ENABLED=0
  fi
  if [[ -n "$kit" ]]; then
    go get "$candidate" filippo.io/age@v1.4.0 golang.org/x/crypto@v0.62.0
    go list -m all >>"$kit/versions.txt"
    link="-s -w"
    if [[ "$CGO_ENABLED" == 1 ]]; then
      link+=" -linkmode=external -extldflags=-static"
    fi
    for package in library sqlitestore core; do
      out="$kit/${driver##*/}-$package"
      go test -c -trimpath -ldflags "$link" -tags sqlite_fts5,sqlite_trial,sqlite_omit_load_extension,osusergo,netgo -o "$out" "./internal/$package"
      if readelf -l "$out" | grep -q INTERP; then
        echo "Unexpected dynamic executable $out" >&2
        exit 1
      fi
    done
    continue
  fi
  trial_flags=("${flags[@]}" -exec "env -u GOTMPDIR" -tags sqlite_fts5,sqlite_trial -count=3 -v)
  if go get "$candidate" filippo.io/age@v1.4.0 golang.org/x/crypto@v0.62.0 && grep "^go " go.mod && go list -m all &&
    go test "${trial_flags[@]}" ./internal/library ./internal/sqlitestore &&
    go test "${trial_flags[@]}" -run '^Test(DurableFindReference|ImportAndRebuildTrial|ConceptPersistence|RememberConcepts|InterruptedImport)$' ./internal/core; then
    echo "$driver passed the initial checks"
  else
    result=1
  fi
done
if [[ -n "$kit" ]]; then
  cd "$kit"
  sha256sum go-sqlite3-* sqlite-* core-test knowledge-test run.sh versions.txt tests/fixtures/schemas/valid/project-manifest-assets.json >SHA256SUMS
fi
exit "$result"
