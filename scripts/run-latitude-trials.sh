#!/usr/bin/env bash
# Runs only the packaged tests. No installation, privileges or network needed.
set -euo pipefail
umask 077
kit="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
mode=latitude
if [[ "${1:-}" == --smoke ]]; then mode=smoke; shift; fi
if [[ $# != 1 || ! -d "$1" ]]; then
  echo "Usage: bash run.sh DIRECTORY (choose a local directory on the intended installation disk)" >&2
  exit 2
fi
storage="$(realpath -e -- "$1")"
model="$(cat /sys/class/dmi/id/product_name)"
if [[ "$mode" == latitude && "$model" != "Latitude 7420" ]]; then
  echo "Expected Latitude 7420, found $model. No benchmark recorded." >&2
  exit 1
fi
[[ "$(uname -sm)" == "Linux x86_64" ]] || { echo "Linux x86_64 required" >&2; exit 1; }
fs="$(stat -f -c %t -- "$storage")"
case "$fs" in
  ef53|9123683e|58465342|f2f52010) ;;
  *) echo "Use local ext, btrfs, XFS or F2FS storage." >&2; exit 1 ;;
esac
cd "$kit"
sha256sum -c SHA256SUMS
report="$(mktemp --suffix=.txt "$storage/switchboard-$mode-XXXXXXXX")"
data="$(mktemp -d "$storage/.switchboard-test-XXXXXXXX")"
trap 'rm -rf -- "$data"' EXIT
export TMPDIR="$data" GOTMPDIR="$data" SB_DRIVER_WORKLOAD=1
unset SB_TRIAL_CRASH_WRITER SB_TEST_MIGRATION_WRITER SB_TRIAL_RECOVERY SB_TRIAL_DRIVER SB_TRIAL_ASSET SB_TRIAL_SECOND
echo "Report saved to $report"
run_suite() {
  printf 'Mode %s\nModel %s\nKernel %s\nFilesystem %s\n' "$mode" "$model" "$(uname -r)" "$(stat -f -c %T -- "$storage")"
  printf 'Desktop %s, session %s\n' "${XDG_CURRENT_DESKTOP:-unknown}" "${XDG_SESSION_TYPE:-unknown}"
  date -u
  grep '^PRETTY_NAME=' /etc/os-release || true
  grep -m1 '^model name' /proc/cpuinfo || true
  grep -E '^(MemTotal|MemAvailable|SwapTotal):' /proc/meminfo || true
  stat -f -c 'Storage blocks %b available %a block size %S' -- "$storage"
  for device in /sys/class/drm/card[0-9]*/device; do
    [[ -r "$device/vendor" && -r "$device/device" ]] || continue
    printf 'GPU PCI %s %s\n' "$(cat "$device/vendor")" "$(cat "$device/device")"
  done
  if unshare --user --map-root-user --net true; then
    echo 'User and network namespace creation succeeded'
  else
    echo 'User and network namespace creation unavailable or denied'
  fi
  cat versions.txt
  ./knowledge-test -test.v -test.timeout=2m || return 1
  ./core-test -test.v -test.timeout=2m -test.run='^Test(CycleZeroRecovery|RegisterText|RegisterTextRefused|ManagedIntake|FindReference|InspectReference)$' || return 1
  for driver in go-sqlite3 sqlite; do
    printf '\nTesting managed import and independent recovery with %s\n' "$driver"
    (cd "$kit/internal/core" && "$kit/$driver-core" -test.v -test.timeout=5m -test.count=3 \
      -test.run='^Test(DurableFindReference|ImportAndRebuildTrial|ConceptPersistence|RememberConcepts|InterruptedImport|ManagedRevision)$') || return 1
    for package in sqlitestore library; do
      binary="./$driver-$package"
      printf '\nTesting %s (%s bytes)\n' "$binary" "$(stat -c %s "$binary")"
      "$binary" -test.timeout=5m -test.count=3 -test.v -test.run='^Test(SQLiteCoordinator|SQLiteDriverTrial|DurableRegistry|DriverWorkload|KeyEncodingWorkload|MigrationOne|ConceptUpgrade|InterruptedMigration|QueueAndShutdown|LocalStorageGate)$' || return 1
    done
  done
  echo "All $mode checks passed."
}
run_suite 2>&1 | tee "$report"
