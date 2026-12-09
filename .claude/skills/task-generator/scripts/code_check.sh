#!/usr/bin/env bash
# Usage: code_check.sh <repo-clone-dir> "keyword or regex" ["another" ...]
#
# Checks a local clone (a full clone, not --depth 1, so history is searchable)
# for each keyword:
#   - current code, tests and docs that already mention it (already shipped, partly
#     implemented, behind a flag, or documented as unsupported on purpose);
#   - commits whose diff added or removed it (shipped then removed on purpose, or reverted);
#   - commit messages that mention it;
#   - branches named after it (unfinished work in the repo itself);
#   - changelog, release notes and docs.
# Use identifiers the change would touch (function, option, syntax, error text), not only the feature's name.
set -uo pipefail

dir="${1:?usage: code_check.sh <repo-clone-dir> keyword...}"; shift
cd "$dir" || { echo "cannot cd to $dir" >&2; exit 2; }
git rev-parse --git-dir >/dev/null 2>&1 || { echo "$dir is not a git repo" >&2; exit 2; }
[ "$(git rev-parse --is-shallow-repository)" = "true" ] && echo "WARNING: shallow clone, history checks are incomplete (git fetch --unshallow)"

for kw in "$@"; do
  echo "=== \"$kw\" ==="
  echo "--- Current code, tests, docs (HEAD)"
  git grep -n -I -i -E -e "$kw" | head -40
  echo "--- Commits whose diff adds or removes it"
  git log --all -i -G"$kw" --format='%h %ad %an: %s' --date=short | head -20
  echo "--- Commit messages"
  git log --all -i --grep="$kw" --format='%h %ad %an: %s' --date=short | head -20
  echo "--- Branches"
  git branch -a --format='%(refname:short)' | grep -i -E -e "$kw"
  echo "--- Changelog, release notes, docs"
  git grep -n -I -i -E -e "$kw" -- '*CHANGELOG*' '*CHANGES*' '*HISTORY*' '*NEWS*' '*RELEASE*' '*ROADMAP*' 'docs/*' 'doc/*' | head -20
done
