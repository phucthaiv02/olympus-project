#!/usr/bin/env bash
# Versions of a task's pushed files, in the layout
#   <task>/version/dockerfile/vN.Dockerfile      vN = 1, 2, ... in order
#   <task>/version/description/vN.md
#   <task>/version/test/vX.Y.Z.patch             X = Dockerfile version, Y = description version it goes with,
#   <task>/version/solution/vX.Y.Z.patch         Z = 1, 2, ... successive versions within that (X, Y)
#   <task>/submission/{task.json,description.md,Dockerfile,test.patch,solution.patch,README.md}
# submission/ is the set that is (or is about to be) pushed: skills read their files from there, and
# `shipd problems create|push -d <task>/submission` pushes it. submission/README.md records which versions it holds.
#
# usage:
#   version.sh list   <task-dir>
#   version.sh save   <task-dir> <dockerfile|description|test|solution> <file> [--on X.Y]
#        copy <file> in as the next version and print its name. test/solution go with --on X.Y, default the
#        Dockerfile and description versions in submission/README.md. An identical copy of the latest version is not saved again.
#   version.sh stage  <task-dir> [--dockerfile vN] [--description vN] [--test vX.Y.Z] [--solution vX.Y.Z]
#        copy the chosen versions into submission/ (others stay) and mark it "Pushed: no".
#   version.sh pushed <task-dir> [<platform version id>]
#        after shipd create/push: write today's date (and the platform version) into submission/README.md.
set -euo pipefail
die() { echo "version.sh: $*" >&2; exit 2; }
cmd="${1:-}"; D="${2:-}"; [ -n "$cmd" ] && [ -d "$D" ] || { sed -n '2,22p' "$0"; exit 2; }
shift 2
V="$D/version"; S="$D/submission"; R="$S/README.md"

ext()  { case "$1" in dockerfile) echo Dockerfile;; description) echo md;; test|solution) echo patch;; *) die "unknown kind $1";; esac; }
dest() { case "$1" in dockerfile) echo Dockerfile;; description) echo description.md;; test) echo test.patch;; solution) echo solution.patch;; esac; }
label(){ case "$1" in dockerfile) echo Dockerfile;; description) echo Description;; test) echo Test;; solution) echo Solution;; esac; }
field(){ [ -f "$R" ] && sed -n "s/^- $1: *\([^ ]*\).*/\1/p" "$R" | head -1 || true; }
setf() { # setf <Label> <value>: replace or append "- Label: value" in README
  [ -f "$R" ] || printf '# Submission\n\n' > "$R"
  if grep -q "^- $1:" "$R"; then sed -i "s|^- $1:.*|- $1: $2|" "$R"
  elif n=$(grep -n '^- ' "$R" | tail -1 | cut -d: -f1) && [ -n "$n" ]; then sed -i "${n}a - $1: $2" "$R"
  else echo "- $1: $2" >> "$R"; fi; }
same() { cmp -s <(tr -d '\r' < "$1") <(tr -d '\r' < "$2"); }
# versions of a kind, sorted numerically (v2 < v10, v1.2.3 < v1.10.1)
vers() { { ls "$V/$1" 2>/dev/null || true; } | { grep -E '^v[0-9.]+\.' || true; } | sed -E "s/\.$(ext "$1")$//" | sort -t. -k1.2,1n -k2,2n -k3,3n; }

case "$cmd" in
list)
  for k in dockerfile description test solution; do printf '%-12s %s\n' "$k" "$(vers $k | tr '\n' ' ')"; done
  [ -f "$R" ] && { echo; grep '^- ' "$R"; } ;;
save)
  k="${1:?kind}"; f="${2:?file}"; shift 2; on=""
  [ "${1:-}" = "--on" ] && on="${2:?X.Y}"
  [ -s "$f" ] || die "no such file $f"
  mkdir -p "$V/$k"; e=$(ext "$k")
  if [ "$k" = dockerfile ] || [ "$k" = description ]; then
    last=$(vers "$k" | tail -1)
    [ -n "$last" ] && same "$f" "$V/$k/$last.$e" && { echo "$last"; exit 0; }
    n=$(( ${last#v} + 1 )); new="v$n"
  else
    if [ -z "$on" ]; then x=$(field Dockerfile); y=$(field Description); [ -n "$x" ] && [ -n "$y" ] || die "--on X.Y needed (no versions in $R)"; on="${x#v}.${y#v}"; fi
    [[ "$on" =~ ^[0-9]+\.[0-9]+$ ]] || die "--on must be X.Y"
    last=$(vers "$k" | grep -E "^v${on//./\\.}\.[0-9]+$" | tail -1 || true)
    [ -n "$last" ] && same "$f" "$V/$k/$last.$e" && { echo "$last"; exit 0; }
    z=0; [ -n "$last" ] && z=${last##*.}; new="v$on.$((z + 1))"
  fi
  cp "$f" "$V/$k/$new.$e"; echo "$new" ;;
stage)
  mkdir -p "$S"
  while [ $# -gt 0 ]; do
    k="${1#--}"; v="${2:?version}"; shift 2; e=$(ext "$k")
    [ -f "$V/$k/$v.$e" ] || die "no $V/$k/$v.$e"
    cp "$V/$k/$v.$e" "$S/$(dest "$k")"; setf "$(label "$k")" "$v"
  done
  setf Pushed no; grep '^- ' "$R" ;;
pushed)
  pv="${1:-}"; setf Pushed "$(date +%F)${pv:+ (platform version $pv)}"; grep '^- ' "$R" ;;
*) die "unknown command $cmd" ;;
esac
