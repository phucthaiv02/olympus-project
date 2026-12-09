#!/usr/bin/env bash
# Usage: dup_search.sh owner/repo "keyword one" "keyword two" ...
# Searches PRs (open, merged, closed), issues, Discussions and commit messages
# for each keyword phrase, so you can see whether an idea was already
# implemented, proposed, declined, or shipped and later removed on purpose
# (the platform's Scope Gate checks all four).
set -uo pipefail
repo="$1"; shift
for kw in "$@"; do
  echo "=== \"$kw\" ==="
  echo "--- PRs (all states)"
  gh search prs --repo "$repo" "$kw" --limit 15 \
    --json number,title,state,url --jq '.[] | "#\(.number) [\(.state)] \(.title)  \(.url)"' 2>/dev/null
  echo "--- Issues (all states)"
  gh search issues --repo "$repo" "$kw" --limit 15 \
    --json number,title,state,labels,commentsCount,url \
    --jq '.[] | "#\(.number) [\(.state)] [\([.labels[].name] | join(","))] (\(.commentsCount) comments) \(.title)  \(.url)"' 2>/dev/null
  echo "    (run issue_check.sh show on every related issue: linked PRs, not_planned, maintainer comments)"
  echo "--- Discussions"
  gh api graphql -f q="repo:$repo $kw" -f query='query($q:String!){search(query:$q,type:DISCUSSION,first:10){nodes{... on Discussion{number title url}}}}' \
    --jq '.data.search.nodes[] | "#\(.number) \(.title)  \(.url)"' 2>/dev/null
  echo "--- Commits (look for add / remove / revert)"
  gh search commits --repo "$repo" "$kw" --limit 15 \
    --json sha,commit --jq '.[] | "\(.sha[0:10]) \(.commit.committer.date[0:10]) \(.commit.message | split("\n")[0])"' 2>/dev/null
done
