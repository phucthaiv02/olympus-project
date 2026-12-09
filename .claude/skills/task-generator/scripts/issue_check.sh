#!/usr/bin/env bash
# Usage:
#   issue_check.sh find owner/repo ["keywords"]   list open issues, most-reacted first (only to check for an existing request; tasks no longer come from GitHub issues)
#   issue_check.sh show owner/repo <number>       state, labels, reactions, every PR that references the issue, and maintainer comments
set -uo pipefail
mode="$1"; repo="$2"

case "$mode" in
  find)
    kw="${3:-}"
    gh search issues --repo "$repo" --state open --sort reactions --limit 40 $kw \
      --json number,title,labels,commentsCount,url \
      --jq '.[] | "#\(.number) [\([.labels[].name] | join(","))] (\(.commentsCount) comments) \(.title)  \(.url)"'
    ;;
  show)
    num="$3"
    gh api "repos/$repo/issues/$num" --jq '"#\(.number) [\(.state)\(if .state_reason then ",\(.state_reason)" else "" end)] \(.title)\n  author=\(.user.login) (\(.author_association)) labels=\([.labels[].name] | join(",")) reactions=\(.reactions.total_count) comments=\(.comments)\n  \(.html_url)"'
    echo "  (state_reason not_planned, or labels such as wontfix/invalid/out-of-scope/declined, mean the maintainers turned it down)"
    echo "  Referencing PRs (any state, any repo, forks included):"
    gh api --paginate "repos/$repo/issues/$num/timeline" \
      --jq '.[] | select(.event=="cross-referenced" and .source.issue.pull_request != null) | "    PR #\(.source.issue.number) [\(.source.issue.state)\(if .source.issue.pull_request.merged_at then ",merged" else "" end)] \(.source.issue.repository.full_name): \(.source.issue.title)  \(.source.issue.html_url)"' 2>/dev/null
    echo "  Linked PRs, closing or referencing commits, duplicate marks:"
    gh api --paginate "repos/$repo/issues/$num/timeline" \
      --jq '.[] | select(.event=="connected" or .event=="disconnected" or .event=="marked_as_duplicate" or ((.event=="closed" or .event=="referenced") and .commit_id != null)) | "    \(.event)\(if .commit_id then " commit " + .commit_id[0:10] else "" end)\(if .commit_url then "  " + .commit_url else "" end)"' 2>/dev/null
    echo "  Maintainer comments (OWNER/MEMBER/COLLABORATOR):"
    gh api --paginate "repos/$repo/issues/$num/comments" \
      --jq '.[] | select(.author_association=="OWNER" or .author_association=="MEMBER" or .author_association=="COLLABORATOR") | "    \(.user.login) \(.created_at[0:10]): \(.body | gsub("\\s+";" ") | .[0:200])"'
    ;;
  *) echo "unknown mode: $mode (expected find or show)" >&2; exit 2 ;;
esac
