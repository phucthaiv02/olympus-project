#!/usr/bin/env bash
# usage: dlock.sh <command...>  — run a docker-heavy command while holding the shared docker lock
L=/c/Users/phuct/AppData/Local/Temp/claude/s/853922115354/scratchpad/docker.lock
until mkdir "$L" 2>/dev/null; do
  # stale lock (>90 min) is broken
  if [ -n "$(find "$L" -maxdepth 0 -mmin +90 2>/dev/null)" ]; then rmdir "$L" 2>/dev/null; continue; fi
  sleep 1
done
echo "$$ $(date +%T) $*" > "$L/owner"
trap 'rm -rf "$L"' EXIT
"$@"
