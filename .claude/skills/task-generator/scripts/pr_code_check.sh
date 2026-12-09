#!/usr/bin/env bash
# Usage: pr_code_check.sh owner/repo [--limit N] [--grep REGEX]... path-or-prefix [path-or-prefix ...]
#
# Finds pull requests (open, merged and closed) whose changed files overlap the
# files or directories the task would touch, newest activity first. A PR can
# implement most of an idea without naming it, so titles are not enough.
#   --limit N     how many PRs to scan (default 300)
#   --grep REGEX  for each overlapping PR, grep the added lines of its diff
#                 (repeatable; use the identifiers the task would add or change)
# Then read the diffs of the hits: gh pr diff <number> --repo owner/repo
set -uo pipefail

repo="${1:?usage: pr_code_check.sh owner/repo [--limit N] [--grep REGEX] path...}"; shift
owner="${repo%%/*}"; name="${repo#*/}"
limit=300; greps=(); paths=()
while [ $# -gt 0 ]; do
  case "$1" in
    --limit) limit="$2"; shift 2 ;;
    --grep) greps+=("$2"); shift 2 ;;
    *) paths+=("$1"); shift ;;
  esac
done
[ ${#paths[@]} -eq 0 ] && { echo "give at least one path or directory prefix" >&2; exit 2; }

query='query($owner:String!,$name:String!,$cursor:String){repository(owner:$owner,name:$name){pullRequests(first:50,after:$cursor,orderBy:{field:UPDATED_AT,direction:DESC}){pageInfo{hasNextPage endCursor} nodes{number title state url files(first:100){nodes{path}}}}}}'

cursor=""; seen=0; hits=0
while [ "$seen" -lt "$limit" ]; do
  args=(-f query="$query" -f owner="$owner" -f name="$name")
  [ -n "$cursor" ] && args+=(-f cursor="$cursor")
  # One line per PR, then a final "@PAGE<TAB>hasNextPage<TAB>endCursor" line (gh's built-in --jq, no jq binary needed).
  page=$(gh api graphql "${args[@]}" --jq '(.data.repository.pullRequests.nodes[] | [.number, .state, .title, .url, ([.files.nodes[]?.path] | join("|"))] | @tsv), (.data.repository.pullRequests.pageInfo | ["@PAGE", .hasNextPage, .endCursor] | @tsv)') \
    || { echo "GraphQL request failed" >&2; break; }

  while IFS=$'\t' read -r num state title url files; do
    [ -z "$num" ] && continue
    [ "$num" = "@PAGE" ] && continue
    matched=()
    for p in "${paths[@]}"; do
      case "|$files|" in *"|$p"*) matched+=("$p") ;; esac
    done
    [ ${#matched[@]} -eq 0 ] && continue
    hits=$((hits + 1))
    echo "PR #$num [$state] $title  $url"
    echo "    touches: ${matched[*]}"
    for rx in "${greps[@]}"; do
      lines=$(gh pr diff "$num" --repo "$repo" 2>/dev/null | grep -E '^\+' | grep -i -E -e "$rx")
      [ -n "$lines" ] && { echo "    adds /$rx/ ($(printf '%s\n' "$lines" | wc -l) lines):"; printf '%s\n' "$lines" | head -3 | cut -c1-160 | sed 's/^/      /'; }
    done
  done <<<"$page"

  seen=$((seen + 50))
  IFS=$'\t' read -r _ has_next cursor <<<"$(printf '%s\n' "$page" | grep '^@PAGE')"
  [ "$has_next" = "true" ] || break
done
echo "scanned about $seen PRs, $hits overlap"
