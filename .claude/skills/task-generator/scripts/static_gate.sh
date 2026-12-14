#!/usr/bin/env bash
# Static gate for a task submission folder (prompt, test.patch, solution.patch, Dockerfile). Prints PASS/WARN/FAIL lines, exits 1 on any FAIL.
set -u
. "$(cd "$(dirname "$0")" && pwd)/../../_shared/desc_limits.env"
D="$(cd "${1:?usage: static_gate.sh <task-dir>}" && pwd)" || exit 2
. "$(cd "$(dirname "$0")" && pwd)/../../_shared/task_files.sh"
cd "$(task_files_dir "$D")" || exit 2   # <task>/submission when present
fail=0
f() { echo "FAIL  $*"; fail=1; }
w() { echo "WARN  $*"; }
p() { echo "PASS  $*"; }

desc=""
for c in description.md task.md; do [ -f "$c" ] && desc="$c" && break; done
if [ -n "$desc" ]; then
  words=$(wc -w < "$desc")
  # rough clause estimate: sentences plus semicolon/colon-separated parts
  clauses=$(tr '\n' ' ' < "$desc" | grep -oE '[.;:][ ]' | wc -l)
  if [ "$words" -gt "$WORDS_HARD" ]; then f "$desc has $words words (hard cap $WORDS_HARD incl. title)"; elif [ "$words" -gt "$WORDS_TARGET" ]; then w "$desc has $words words (target about $WORDS_TARGET; check the scope)"; else p "$desc has $words words"; fi
  echo "INFO  ~$clauses sentence/clause breaks in $desc; count requirement clauses by hand, keep <= $CLAUSES_MAX"
  # prechecks reject any non-ASCII character (U+200B from web edits, em dash from translation)
  if LC_ALL=C grep -qP '[^\x00-\x7F]' "$desc"; then f "$desc has non-ASCII characters (precheck FAIL): $(LC_ALL=C grep -noP '[^\x00-\x7F]+' "$desc" | head -3 | tr '\n' ' ')"; fi
  grep -q $'\r' "$desc" && w "$desc has CRLF line endings"
  if grep -qiE 'other cases (keep|remain)|unchanged|currently (fails|returns|throws)|not part of this' "$desc"; then
    w "$desc contains phrasing commonly flagged by prompt reviewers (unchanged behavior / current bug / out-of-scope sentence)"
  fi
else
  f "no description.md or task.md"
fi

for x in Dockerfile test.patch solution.patch; do [ -f "$x" ] || f "missing $x"; done

if [ -f test.patch ]; then
  # test.sh lives inside test.patch for these tasks: inspect its added lines
  added=$(grep -E '^\+' test.patch | grep -vE '^\+\+\+')
  if echo "$added" | grep -qE 'go install|pip install|npm (install|i |ci)|yarn (add|install)|pnpm (add|install)|cargo (install|add)|apt(-get)? install'; then f "install step added in test.patch (test.sh must not install)"; fi
  # building the patched tool in new mode (e.g. 'go build ./cmd/llgo') is legitimate; the platform never flagged it
  echo "$added" | grep -qE 'go build|cargo build|mvn (install|package)|gradle(w)? build|cmake --build|make( |$)' && w "build step in test.patch: only OK if the test runner needs it and the image can't prebuild it"
  # test.sh must be executable in the patch header (precheck test_patch_format WARN otherwise)
  grep -A1 -E '^diff --git a/(.*/)?test\.sh b/' test.patch | grep -q 'new file mode 100644' && f "test.sh is added with mode 100644; it must be 100755"
  if echo "$added" | grep -qE '\|\| true'; then w "'|| true' in test.patch (fine after a junit converter if the exit code is propagated elsewhere, otherwise it swallows failures): $(echo "$added" | grep -m1 '|| true' | cut -c1-100)"; fi
  if echo "$added" | grep -qE 'go test.* -skip'; then w "'go test -skip' is often rejected as an invalid flag"; fi
  # files the patch creates (modified existing files keep their names)
  newfiles=$(awk '/^diff --git /{f=$4; sub(/^b\//,"",f)} /^new file mode/{print f}' test.patch | grep -vE '(^|/)test\.sh$')
  # prechecks (predictable_test_names) FAIL when a new test FILE name is guessable, even inside a hashed folder
  for n in $newfiles; do
    b=$(basename "$n")
    if echo "$b" | grep -qiE '(_test\.|^test_|test\.[a-z]+$|tests?\.[a-z]+$|_spec\.|\.spec\.|\.test\.)'; then
      echo "$b" | grep -qE '[0-9a-f]{6}' || f "new test file name without a random hash (precheck predictable_test_names): $n"
    elif ! echo "$n" | grep -qE '[0-9a-f]{6}'; then w "new test path without a random hash suffix: $n"; fi
  done
  if grep -E '^--- a/' test.patch | grep -vE '/dev/null' | grep -qE 'test'; then
    w "test.patch modifies an existing file; do not edit existing repo tests: $(grep -E '^--- a/' test.patch | head -3 | tr '\n' ' ')"
  fi
fi

if [ -f Dockerfile ]; then
  if grep -E '^[[:space:]]*(RUN|&&|;)|&&|;' Dockerfile | grep -qE '(^|[;&|[:space:]])((go|npm|yarn|pnpm|cargo|mvn|gradle|make) test|(python[0-9.]* -m )?(pytest|jest|vitest|ctest)([[:space:]]|$))'; then f "Dockerfile runs tests (hard fail)"; fi
  grep -qE '(npm install|yarn install|pnpm install)' Dockerfile && w "use lockfile installs (npm ci / yarn --frozen-lockfile / pnpm --frozen-lockfile)"
  grep -qE 'cargo (build|fetch)' Dockerfile && ! grep -qE -- '--locked' Dockerfile && w "cargo without --locked"
  grep -qE 'pip install' Dockerfile && grep -qE '(>=|~=)' Dockerfile && w "unpinned pip versions"
  if grep -qE 'pip install' Dockerfile; then
    # the editable-install rule is about Python projects; a Go/C++ repo may pip-install helper packages
    if grep -qiE '"language"[[:space:]]*:[[:space:]]*"python"' task.json 2>/dev/null; then
      grep -qE 'pip install.*(--no-deps).*-e|pip install.*-e.*--no-deps' Dockerfile || f "pip install without '--no-deps -e .' editable project install"
    fi
    grep -qE '(>=|~=|\*)' Dockerfile && w "unpinned versions in Dockerfile (>=, ~=, *)"
  fi
  if [ "$(grep -cE 'go[0-9.]+\.linux-amd64|openjdk|rustup|nvm install' Dockerfile)" -gt 0 ]; then
    w "extra toolchain installed: explain it in a Dockerfile comment (WARN otherwise)"
  fi
fi

# patches apply on a clean checkout of the pinned commit
repo=$(ls -d */.git 2>/dev/null | head -1 | xargs -r dirname)
if [ -z "$repo" ]; then   # the clone sits in <task>, the files in <task>/submission
  repo=$(cd "$D" && ls -d */.git 2>/dev/null | head -1 | xargs -r dirname); [ -n "$repo" ] && repo="$(cd "$D" && pwd)/$repo"
fi
if [ -n "$repo" ]; then
  tmp=$(mktemp -d); git -C "$repo" worktree add -q --detach "$tmp/w" HEAD 2>/dev/null
  if [ -d "$tmp/w" ]; then
    git -C "$tmp/w" apply --check "$PWD/test.patch" 2>/dev/null && p "test.patch applies to clean checkout" || f "test.patch does not apply"
    git -C "$tmp/w" apply "$PWD/test.patch" 2>/dev/null
    git -C "$tmp/w" apply --check "$PWD/solution.patch" 2>/dev/null && p "solution.patch applies on top of test.patch" || f "solution.patch does not apply on test.patch"
    git -C "$repo" worktree remove --force "$tmp/w" 2>/dev/null
  fi
else
  echo "INFO  no cloned repo dir here (run 'make clone' in the folder) – skipped patch apply check"
fi
exit $fail
