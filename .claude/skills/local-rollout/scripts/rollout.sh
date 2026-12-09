#!/usr/bin/env bash
# Usage: rollout.sh <task-dir> <repo-clone> [--model "sonnet[1m]"] [--timeout-min 180] [--max-turns 1000] [--threshold 500000]
#
# Rollout ở local, mô phỏng một run Vega (harness claude_code) trên platform:
#   1. build image của task từ Dockerfile, trên bản clone sạch tại commit trong task.json (không apply patch nào);
#   2. build image rollout = image task + Claude Code;
#   3. agent chỉ nhận đúng những gì platform đưa: repo ở /app tại commit, và prompt dựng từ description.md
#      theo prompt_template.md (không có test.patch, solution.patch hay file nào khác của task);
#   4. chạy `claude -p` (auto-compact mặc định như harness), lưu stream-json;
#   5. lưu thay đổi của agent (workspace.diff); không chấm test, rollout local chỉ đo sequence length;
#   6. tính sequence length (seqlen.js). PASS khi sequence length >= threshold (mặc định 500000).
#   7. phân tích diễn tiến của agent (analyze.js) để đánh giá: analysis.md.
# Kết quả nằm ở <task-dir>/rollouts/<thời-điểm>/: prompt.md, stream.jsonl, workspace.diff,
# seqlen.json, analysis.md, summary.txt.
# Auth: truyền nguyên biến môi trường ANTHROPIC_API_KEY hoặc CLAUDE_CODE_OAUTH_TOKEN của máy vào container
# (script không đọc, không in giá trị).
set -uo pipefail
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'

TASK="${1:?usage: rollout.sh <task-dir> <repo-clone> [options]}"; REPO="${2:?thiếu repo-clone}"; shift 2
MODEL="sonnet[1m]"; TIMEOUT_MIN=180; MAX_TURNS=1000; THRESHOLD=500000
while [ $# -gt 0 ]; do case "$1" in
  --model) MODEL="$2"; shift 2 ;;
  --timeout-min) TIMEOUT_MIN="$2"; shift 2 ;;
  --max-turns) MAX_TURNS="$2"; shift 2 ;;
  --threshold) THRESHOLD="$2"; shift 2 ;;
  *) echo "tham số lạ: $1" >&2; exit 2 ;; esac; done

HERE="$(cd "$(dirname "$0")" && pwd)"
TASK="$(cd "$TASK" && pwd)"; REPO="$(cd "$REPO" && pwd)"
for f in task.json description.md Dockerfile; do [ -s "$TASK/$f" ] || { echo "thiếu $TASK/$f" >&2; exit 2; }; done
[ -n "${ANTHROPIC_API_KEY:-}${CLAUDE_CODE_OAUTH_TOKEN:-}" ] || { echo "chưa có ANTHROPIC_API_KEY hoặc CLAUDE_CODE_OAUTH_TOKEN trong môi trường" >&2; exit 2; }
sha=$(tr -d '\r\n' < "$TASK/task.json" | grep -oE '"githubCommitHash" *: *"[0-9a-f]{40}"' | grep -oE '[0-9a-f]{40}')
[ -n "$sha" ] || { echo "task.json thiếu githubCommitHash" >&2; exit 2; }

slug=$(basename "$TASK" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9\n-' '-')
IMG="rollout-task-$slug"; RIMG="rollout-agent-$slug"; C="rollout-$slug-$$"
OUT="$TASK/rollouts/$(date +%Y%m%d-%H%M%S)"; mkdir -p "$OUT"
log() { echo "[$(date +%H:%M:%S)] $*" | tee -a "$OUT/summary.txt"; }

# --- prompt -------------------------------------------------------------------
TPL="$HERE/../prompt_template.md"
if [ -s "$TPL" ] && grep -q '{{DESCRIPTION}}' "$TPL"; then
  node -e 'const fs=require("fs");const [t,d]=process.argv.slice(1);process.stdout.write(fs.readFileSync(t,"utf8").replace("{{DESCRIPTION}}",fs.readFileSync(d,"utf8").trim()))' "$TPL" "$TASK/description.md" > "$OUT/prompt.md"
  [ -f "$TPL.verified" ] || log "CẢNH BÁO: prompt_template.md chưa được lấy từ trajectory thật của platform (chạy capture_prompt.js)"
else
  cp "$TASK/description.md" "$OUT/prompt.md"; log "CẢNH BÁO: không có prompt_template.md, dùng nguyên description"
fi

# --- images -------------------------------------------------------------------
W=$(mktemp -d); cleanup() { docker rm -f "$C" >/dev/null 2>&1; rm -rf "$W"; }; trap cleanup EXIT
git clone -q --no-hardlinks "$REPO" "$W/src" && git -C "$W/src" -c advice.detachedHead=false checkout -q "$sha" || { log "không checkout được $sha"; exit 2; }
git -C "$W/src" submodule update --init --recursive -q 2>/dev/null
log "build image task ($sha)"
docker build -q -f "$TASK/Dockerfile" -t "$IMG" "$W/src" > "$OUT/build.log" 2>&1 || { log "build image task FAIL (xem build.log)"; exit 1; }
log "build image rollout (thêm Claude Code)"
docker build -q -t "$RIMG" - >> "$OUT/build.log" 2>&1 <<EOF || { log "build image rollout FAIL (xem build.log)"; exit 1; }
FROM $IMG
RUN (command -v curl >/dev/null || (apt-get update -qq && apt-get install -y -qq curl ca-certificates) || apk add --no-cache curl bash) \\
 && curl -fsSL https://claude.ai/install.sh | bash
ENV PATH=/root/.local/bin:\$PATH IS_SANDBOX=1 DISABLE_AUTOUPDATER=1 DISABLE_TELEMETRY=1
WORKDIR /app
EOF

# --- agent run ------------------------------------------------------------------
docker run -d --name "$C" -e ANTHROPIC_API_KEY -e CLAUDE_CODE_OAUTH_TOKEN "$RIMG" sleep infinity >/dev/null || { log "không chạy được container"; exit 1; }
log "agent: claude -p --model $MODEL, tối đa $TIMEOUT_MIN phút, $MAX_TURNS turn"
start=$(date +%s)
timeout "${TIMEOUT_MIN}m" docker exec -i -w /app "$C" claude -p --model "$MODEL" --output-format stream-json --verbose \
  --dangerously-skip-permissions --disallowedTools WebFetch WebSearch --max-turns "$MAX_TURNS" \
  < "$OUT/prompt.md" > "$OUT/stream.jsonl" 2> "$OUT/agent.stderr"
rc=$?; log "agent kết thúc, exit=$rc, $(( ($(date +%s) - start) / 60 )) phút"

# --- thay đổi của agent (để xem agent làm gì; không chấm) -----------------------------
docker exec -w /app "$C" sh -c 'git add -A >/dev/null 2>&1; git diff --cached --stat; git diff --cached --binary' > "$OUT/workspace.diff"

# --- sequence length ------------------------------------------------------------------
node "$HERE/seqlen.js" "$OUT/stream.jsonl" > "$OUT/seqlen.json"
seq=$(node -e 'console.log(require(process.argv[1]).sequenceLength)' "$OUT/seqlen.json")
comp=$(node -e 'console.log(require(process.argv[1]).compactions)' "$OUT/seqlen.json")
cost=$(node -e 'console.log(require(process.argv[1]).costUsd)' "$OUT/seqlen.json")
verdict="FAIL"; [ "$seq" -ge "$THRESHOLD" ] && verdict="PASS"
log "model=$MODEL sequence_length=$seq compactions=$comp cost_usd=$cost"
node "$HERE/analyze.js" "$OUT/stream.jsonl" --threshold "$THRESHOLD" > "$OUT/analysis.md" 2>> "$OUT/agent.stderr"
log "phân tích: $OUT/analysis.md (tín hiệu: $(grep -c "^- [A-Z_]*:" "$OUT/analysis.md" || true))"
log "KẾT QUẢ: $verdict (ngưỡng $THRESHOLD)  -> $OUT"
[ "$verdict" = PASS ]
