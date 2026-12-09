#!/usr/bin/env bash
# Quản lý REPO-SLOTS.csv (chỉ chứa repo đạt) ở gốc project.
#
#   slots.sh js owner/repo ...      in slot_check.js đã điền REPOS, để gửi vào javascript_tool
#   slots.sh save <kết-quả.csv>     lưu CSV do slot_check.js trả về: repo đạt thì ghi/cập nhật,
#                                   repo không đạt thì xóa khỏi file (nếu có); in tóm tắt
#   slots.sh usable                 in CSV các repo đạt và còn hiệu lực (kiểm trong 5 ngày)
#   slots.sh need owner/repo ...    in các repo cần kiểm (chưa có trong file hoặc đã hết hạn)
#
# Đạt: eligible=yes, all_used <= 5, mine_used < mine_cap. Hiệu lực: 5 ngày.
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
FILE="${SLOTS_FILE:-$ROOT/REPO-SLOTS.csv}"
JS="$(dirname "$0")/slot_check.js"
HEADER="repo,checked,eligible,license,all_used,all_cap,mine_used,mine_cap,note"
MAX_AGE_DAYS=5
MAX_USED_ALL=5

[ -f "$FILE" ] || echo "$HEADER" > "$FILE"
today=$(date -u +%Y-%m-%d)
cutoff=$(date -u -d "$today - $MAX_AGE_DAYS days" +%Y-%m-%d)

# awk lọc theo quy tắc đạt; cột note có thể có dấu phẩy trong ngoặc kép nhưng nằm cuối nên không ảnh hưởng.
pass_awk='BEGIN{FS=","} NR>1 && $3=="yes" && $5!="" && $5+0<=max && $7!="" && $8!="" && $7+0<$8+0'

case "${1:-}" in
  js)
    shift
    [ $# -gt 0 ] || { echo "cần ít nhất một owner/repo" >&2; exit 2; }
    list=$(printf '"%s",' "$@"); list="[${list%,}]"
    sed "s#^const REPOS = .*#const REPOS = $list;#" "$JS" | grep -v '^//'
    ;;
  save)
    in="${2:?cần file CSV kết quả}"
    tr -d '\r' < "$in" | grep -v '^repo,' | grep -v '^$' > "$FILE.new"
    checked=$(cut -d, -f1 "$FILE.new" | sort -u)
    # bỏ dòng cũ của các repo vừa kiểm, thêm lại các repo vừa kiểm mà đạt
    { echo "$HEADER"
      tr -d '\r' < "$FILE" | awk -F, -v list="$(printf '%s ' $checked)" \
        'BEGIN{n=split(list,a," "); for(i=1;i<=n;i++) seen[tolower(a[i])]=1} NR>1 && !(tolower($1) in seen)'
      (echo "$HEADER"; cat "$FILE.new") | awk -v max=$MAX_USED_ALL "$pass_awk"
    } > "$FILE.tmp" && mv "$FILE.tmp" "$FILE"
    (echo "$HEADER"; cat "$FILE.new") | awk -F, -v max=$MAX_USED_ALL 'NR>1{
        ok = ($3=="yes" && $5!="" && $5+0<=max && $7!="" && $8!="" && $7+0<$8+0)
        why = ""
        if ($3!="yes") why = why " not-eligible"
        if ($5=="" ) why = why " thiếu-số"; else if ($5+0>max) why = why " toàn-platform-" $5 "/" $6
        if ($7!="" && $8!="" && $7+0>=$8+0) why = why " hết-slot-của-tôi"
        printf "%-40s %s\n", $1, ok ? "đạt (" $5 "/" $6 ") -> đã lưu" : "không đạt:" why " -> không lưu"
      }'
    rm -f "$FILE.new"
    ;;
  usable)
    echo "$HEADER"
    tr -d '\r' < "$FILE" | awk -F, -v max=$MAX_USED_ALL -v cut="$cutoff" "$pass_awk"' && $2>=cut'
    ;;
  need)
    shift
    for r in "$@"; do
      d=$(tr -d '\r' < "$FILE" | awk -F, -v r="$r" 'tolower($1)==tolower(r){print $2}')
      if [ -z "$d" ]; then echo "$r  (chưa có)"; elif [[ "$d" < "$cutoff" ]]; then echo "$r  (hết hạn, kiểm $d)"; fi
    done
    ;;
  *) sed -n '2,12p' "$0"; exit 2 ;;
esac
