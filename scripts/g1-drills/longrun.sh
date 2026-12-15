#!/bin/sh
# G1 long-running session loop (seventh follow-up), run inside one sandbox.
# Repeats the real-workload drill and the SQLite workload until the deadline,
# reusing the same sandbox, /tmp and caches the whole time. Prints one
# summary line per iteration plus totals; key=value only.
# Usage: sh /g1/longrun.sh SECONDS
END=$(( $(date +%s) + $1 ))
i=0; okt=0; failt=0
: >/tmp/longrun-fails
while [ "$(date +%s)" -lt "$END" ]; do
  i=$((i + 1))
  out="$(sh /g1/workloads.sh w 2>/dev/null; python3 -I /g1/db_workload.py /workspace/g1.sqlite 2>/dev/null)"
  ok=$(printf '%s\n' "$out" | grep -cE '=(ok|pass)$')
  fail=$(printf '%s\n' "$out" | grep -cE '=fail')
  printf '%s\n' "$out" | grep -E '=fail' | cut -d= -f1 >>/tmp/longrun-fails
  seccomp=$(awk '/^Seccomp:/{print $2}' /proc/self/status)
  echo "iter_${i}=ok:${ok},fail:${fail},seccomp:${seccomp},t:$(( $(date +%s) - END + $1 ))"
  okt=$((okt + ok)); failt=$((failt + fail))
done
echo "long_iterations=$i"
echo "long_checks_ok=$okt"
echo "long_checks_fail=$failt"
echo "long_failed_checks=$(sort -u /tmp/longrun-fails | tr '\n' ' ' | sed 's/ $//')"
