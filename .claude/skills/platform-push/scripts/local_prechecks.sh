#!/usr/bin/env bash
# Usage: local_prechecks.sh <task-dir> [<repo-clone-at-commit>] [--existing]
#   Kiểm các file trong <task-dir>/submission/ (nếu có), đúng thư mục truyền cho shipd -d.
#   --existing: task đã có trên platform (đẩy bản cập nhật); slot chỉ còn là cảnh báo.
# Kiểm ở local những gì prechecks của platform kiểm, trước khi push:
#   task.json, description.md, Dockerfile, test.patch, solution.patch (đúng tên file CLI shipd đọc).
# In PASS/WARN/FAIL từng dòng; exit 1 nếu có FAIL.
# Có <repo-clone> thì kiểm thêm: test.patch và solution.patch apply sạch tại commit, và solution apply sau test.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
WORDS_TARGET=330; WORDS_HARD=1000   # giới hạn description (WORDS_HARD tính cả title)
existing=0; args=(); for a in "$@"; do [ "$a" = "--existing" ] && existing=1 || args+=("$a"); done
D="${args[0]:?usage: local_prechecks.sh <task-dir> [repo-clone] [--existing]}"; REPO="${args[1]:-}"
[ -n "$REPO" ] && REPO="$(cd "$REPO" && pwd)"
. "$HERE/../../_shared/task_files.sh"
cd "$(task_files_dir "$D")" || exit 2   # <task>/submission: the files shipd pushes
fail=0
f() { echo "FAIL  $*"; fail=1; }
w() { echo "WARN  $*"; }
p() { echo "PASS  $*"; }

for x in task.json description.md Dockerfile test.patch solution.patch; do [ -s "$x" ] || f "thiếu hoặc rỗng: $x"; done

# --- task.json ---------------------------------------------------------------
if [ -s task.json ]; then
  j=$(tr -d '\r\n' < task.json)
  get() { printf '%s' "$j" | grep -oE "\"$1\" *: *\"[^\"]*\"" | head -1 | sed -E 's/.*: *"([^"]*)"/\1/'; }
  title=$(get title); lang=$(get language); cat=$(get category)
  url=$(get githubRepoUrl); sha=$(get githubCommitHash); mode=$(get testOutputMode)
  [ -n "$title" ] && p "title: $title" || f "task.json thiếu title"
  # CLI nhận mã viết thường; tên hiển thị ("Go", "Feature Request") làm `problems create` trả Server Error
  case "$lang" in python|typescript|javascript|go|rust|cpp|java) p "language: $lang" ;; *) f "language '$lang' phải là mã viết thường: python/typescript/javascript/go/rust/cpp/java" ;; esac
  case "$cat" in feature_request|bugfix|refactor) p "category: $cat" ;; *) f "category '$cat' phải là mã viết thường: feature_request/bugfix/refactor" ;; esac
  [[ "$url" =~ ^https://github\.com/[^/]+/[^/]+$ ]] && p "repo: $url" || f "githubRepoUrl phải dạng https://github.com/owner/repo (đang là '$url')"
  [[ "$sha" =~ ^[0-9a-f]{40}$ ]] && p "commit: $sha" || f "githubCommitHash phải là SHA 40 ký tự (đang là '$sha')"
  [ "$mode" = "junit_xml" ] && p "testOutputMode: junit_xml" || f "testOutputMode phải là junit_xml (đang là '$mode')"
  # slot của repo: còn trong danh sách đạt và trong hạn 5 ngày
  slots="$HERE/../../slot-check/scripts/slots.sh"
  if [ -x "$slots" ] && [ -n "$url" ]; then
    r=${url#https://github.com/}
    if bash "$slots" usable | cut -d, -f1 | grep -qix "$r"; then p "slot: $r còn trong danh sách đạt"; else [ "$existing" = 1 ] && w "slot: $r không có trong 'slots.sh usable' (task đã có nên chỉ cảnh báo)" || f "slot: $r không có trong 'slots.sh usable' (hết hạn hoặc không đạt) -> chạy slot-check"; fi
  fi
fi

# --- description ---------------------------------------------------------------
if [ -s description.md ]; then
  words=$(( $(wc -w < description.md) + $(printf '%s' "${title:-}" | wc -w) ))
  [ "$words" -le "$WORDS_HARD" ] && p "description + title: $words từ (giới hạn $WORDS_HARD)" || f "description + title: $words từ, vượt $WORDS_HARD"
  [ "$words" -gt "$WORDS_TARGET" ] && w "description dài ($words từ): kiểm lại phạm vi"
  grep -nE 'https?://' description.md && f "description có URL"
  grep -nE '^\s*(#{1,6}\s|[-*+]\s|[0-9]+\.\s)' description.md && f "description có heading hoặc danh sách"
  grep -n '^```' description.md && f "description có code block"
  grep -niE '\b(challenge|quest|olympus|shipd)\b' description.md && f "description lộ quest"
  grep -niE '\b(hidden tests?|benchmark|the agents?)\b' description.md && f "description nhắc test ẩn/benchmark/agent"
  grep -niE '\b(you can|you may|you could|optionally|feel free)\b' description.md && w "description có câu mơ hồ"
fi

# --- patches -------------------------------------------------------------------
if [ -s test.patch ] && [ -s solution.patch ]; then
  size=$(( $(wc -c < test.patch) + $(wc -c < solution.patch) ))
  [ "$size" -lt 6291456 ] && p "tổng kích thước patch: $size byte (< 6 MB)" || f "tổng kích thước patch $size byte, vượt 6 MB"
  tfiles=$(grep -E '^\+\+\+ b/' test.patch | sed 's#^+++ b/##')
  sfiles=$(grep -E '^\+\+\+ b/' solution.patch | sed 's#^+++ b/##')
  printf '%s\n' "$tfiles" | grep -qx 'test.sh' && p "test.patch có test.sh ở gốc repo" || f "test.patch không thêm test.sh ở gốc repo"
  leak=$(printf '%s\n%s\n' "$tfiles" "$sfiles" | grep -iE '(^|/)[^/]*(challenge|quest|olympus|shipd)[^/]*(/|$)')
  [ -z "$leak" ] && p "không có file/thư mục lộ quest" || f "đường dẫn lộ quest: $(echo $leak)"
  grep -E '^\+' test.patch solution.patch | grep -vE '^[^:]*:\+\+\+' | grep -iE '\b(olympus|shipd|quest)\b|\bchallenge\b' | head -3 | sed 's/^/      /' | grep -q . \
    && { f "nội dung patch có chữ lộ quest:"; grep -E '^\+' test.patch solution.patch | grep -vE '^[^:]*:\+\+\+' | grep -iE '\b(olympus|shipd|quest)\b|\bchallenge\b' | head -3 | cut -c1-150 | sed 's/^/      /'; }
  overlap=$(comm -12 <(printf '%s\n' "$tfiles" | sort -u) <(printf '%s\n' "$sfiles" | sort -u))
  [ -z "$overlap" ] && p "test.patch và solution.patch không sửa chung file" || f "hai patch cùng sửa: $(echo $overlap)"
  ntest=$(printf '%s\n' "$sfiles" | grep -ciE '(^|/)(tests?|__tests__|spec)(/|$)|_test\.|\.test\.|\.spec\.|(^|/)test_[^/]*$')
  [ "$ntest" -eq 0 ] && p "solution.patch không sửa file test" || w "solution.patch sửa $ntest file trông như file test"
  nsrc=$(printf '%s\n' "$tfiles" | grep -v '^test.sh$' | grep -viE '(^|/)(tests?|__tests__|spec|testdata|fixtures?)(/|$)|_test\.|\.test\.|\.spec\.|(^|/)test_[^/]*$|conftest\.py$' | grep -c .)
  [ "$nsrc" -eq 0 ] && p "test.patch chỉ có test và test.sh" || w "test.patch có $nsrc file không giống file test (không được chứa code solution)"
  ts=$(awk '/^\+\+\+ b\/test.sh$/{on=1;next} /^diff --git/{on=0} on && /^\+/{print substr($0,2)}' test.patch)
  if [ -n "$ts" ]; then
    echo "$ts" | grep -q -- '--output_path' && p "test.sh nhận --output_path" || f "test.sh không xử lý --output_path"
    echo "$ts" | grep -qE '\bbase\b' && echo "$ts" | grep -qE '\bnew\b' && p "test.sh có hai mode base/new" || f "test.sh thiếu mode base hoặc new"
    echo "$ts" | grep -nE -- '(^|\s)(-x|--exitfirst|--bail|--failfast|-failfast|--fail-fast|--maxfail(=|\s)1)(\s|$)' && f "test.sh có cờ fail-fast"
    echo "$ts" | grep -nE '\b(pip|npm|yarn|pnpm|apt-get|apk|go get|cargo install) (install|add)\b|curl |wget ' && f "test.sh cài đặt hoặc tải mạng (container chạy --network none)"
  fi
fi

# --- Dockerfile ------------------------------------------------------------------
if [ -s Dockerfile ]; then
  grep -qE '^FROM public\.ecr\.aws/d3j8x8q7/olympus-base-(python|typescript|go|rust|jvm|cpp):' Dockerfile && p "FROM base image olympus" || f "FROM phải là public.ecr.aws/d3j8x8q7/olympus-base-<language>:latest"
  last_wd=$(grep -E '^WORKDIR' Dockerfile | tail -1 | awk '{print $2}')
  [ "$last_wd" = "/app" ] && p "WORKDIR /app" || f "WORKDIR cuối phải là /app (đang là '$last_wd')"
  last=$(grep -vE '^\s*(#|$)' Dockerfile | tail -1)
  echo "$last" | grep -qE '^CMD \["/bin/bash"\]' && p 'kết thúc bằng CMD ["/bin/bash"]' || f "dòng cuối phải là CMD [\"/bin/bash\"] (đang là: $last)"
  grep -nE '^RUN .*(pytest|go test|cargo test|npm (run )?test|yarn test|pnpm test|jest|vitest|mocha|mvn (.* )?test|gradle(w)? (.* )?test|ctest|\./test\.sh|make test)' Dockerfile && f "Dockerfile chạy test trong RUN"
  grep -nE '(test|solution)\.patch' Dockerfile && f "Dockerfile dùng test.patch/solution.patch (phải build được khi chưa apply)"
fi

# --- apply tại commit ---------------------------------------------------------------
if [ -n "$REPO" ] && [ -n "${sha:-}" ]; then
  W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
  if git clone -q --no-checkout "$REPO" "$W/r" 2>/dev/null && git -C "$W/r" checkout -q "$sha" 2>/dev/null; then
    git -C "$W/r" apply --check "$PWD/test.patch" 2>/dev/null && p "test.patch apply sạch tại $sha" || f "test.patch không apply được tại $sha"
    git -C "$W/r" apply --check "$PWD/solution.patch" 2>/dev/null && p "solution.patch apply sạch tại $sha" || f "solution.patch không apply được tại $sha"
    git -C "$W/r" apply "$PWD/test.patch" 2>/dev/null && { git -C "$W/r" apply --check "$PWD/solution.patch" 2>/dev/null && p "solution.patch apply sau test.patch" || f "solution.patch không apply được sau test.patch"; }
  else
    f "không checkout được $sha từ $REPO"
  fi
fi

exit $fail
