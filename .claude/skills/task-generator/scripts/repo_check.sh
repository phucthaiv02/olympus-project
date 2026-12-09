#!/usr/bin/env bash
# Usage: repo_check.sh owner/repo [owner/repo ...]
# Prints the hard eligibility facts for each repo: stars, language,
# license, archived flag, last commit on the default branch, and its SHA.
set -uo pipefail

# Allow-list from the platform docs (Creating Challenges > Pick a repo), 2026-12-09.
# Anything else (ISC, 0BSD, Unlicense, Zlib, MPL, GPL family, NOASSERTION...) is not allowed: the repo is dropped.
ALLOWED_LICENSES="MIT
BSD-1-Clause BSD-2-Clause BSD-2-Clause-Flex BSD-2-Clause-FreeBSD BSD-2-Clause-Modification BSD-2-Clause-Patent BSD-2-Clause-Views
BSD-3-Clause BSD-3-Clause-Attribution BSD-3-Clause-EricHeitz BSD-3-Clause-HealthLevelSeven BSD-3-Clause-LBNL BSD-3-Clause-Modification
BSD-3-Clause-OpenMPI BSD-3-Clause-plus-CMU-Attribution BSD-3-Clause-plus-Paul-Mackerras-Attribution BSD-3-Clause-plus-Tommi-Komulainen-Attribution
BSD-4-Clause BSD-4-Clause-Argonne BSD-4-Clause-Atmel BSD-4-Clause-Giffin BSD-4-Clause-PC-SC-Lite BSD-4-Clause-Plus-Modification-Notice
BSD-4-Clause-UC BSD-4-Clause-Visigoth BSD-4-Clause-Vocal BSD-4-Clause-Wasabi BSD-4.3TAHOE BSD-5-Clause BSD-FatFs
BSD-Mixed-2-Clause-And-3-Clause BSD-Protection BSD-Source-Code
BSL-1.0 BLAS GNU-All-permissive-Copying-License
Apache-2.0 Apache-2.0-Modified Apache-with-LLVM-Exception Apache-with-Runtime-Exception
CC-BY-1.0 CC-BY-2.0 CC-BY-2.5 CC-BY-3.0 CC-BY-4.0"
ALLOWED_LICENSES=$(echo $ALLOWED_LICENSES)
cutoff=$(date -u -d '12 months ago' +%Y-%m-%d 2>/dev/null || date -u -v-12m +%Y-%m-%d)

for repo in "$@"; do
  info=$(gh api "repos/$repo" --jq '[.stargazers_count, (.language // "?"), (.license.spdx_id // "NONE"), .archived, .default_branch] | @tsv' 2>/dev/null) || {
    echo "$repo  ERROR: cannot fetch repo"; continue; }
  IFS=$'\t' read -r stars lang license archived branch <<<"$info"
  commit=$(gh api "repos/$repo/commits/$branch" --jq '[.sha, .commit.committer.date[0:10]] | @tsv' 2>/dev/null)
  IFS=$'\t' read -r sha date <<<"$commit"

  problems=(); drop=0
  [ "$stars" -lt 500 ] && problems+=("stars<500")
  [ "$archived" = "true" ] && problems+=("archived")
  [[ "$date" < "$cutoff" ]] && problems+=("no commit since $cutoff")
  case " TypeScript JavaScript Python Go Rust C++ Java " in
    *" $lang "*) ;; *) problems+=("language=$lang") ;; esac
  case " $ALLOWED_LICENSES " in
    *" $license "*) ;; *) drop=1; problems+=("license=$license not allowed") ;; esac

  verdict="OK"; [ ${#problems[@]} -gt 0 ] && verdict="CHECK: ${problems[*]}"; [ "$drop" = 1 ] && verdict="DROP: ${problems[*]}"
  printf '%s\n  stars=%s lang=%s license=%s branch=%s\n  last_commit=%s sha=%s\n  %s\n' \
    "$repo" "$stars" "$lang" "$license" "$branch" "$date" "$sha" "$verdict"
done
