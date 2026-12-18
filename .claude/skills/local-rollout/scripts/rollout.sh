#!/usr/bin/env bash
# Usage: rollout.sh <task-dir> <repo-clone> [--model "sonnet[1m]"] [--timeout-min 180] [--max-turns 1000] [--threshold 500000]
#                   [--open-network] [--update-harness]
#
# Rollout ở local, mô phỏng một run Vega (harness claude_code) trên platform:
#   1. lấy image duy nhất của task (_shared/task_image.sh: build từ Dockerfile trên bản clone sạch tại commit trong
#      task.json, dùng lại nếu Dockerfile/commit/base image không đổi); đây cũng là image task-generator (tự kiểm) và fp-check dùng;
#   2. không build image phái sinh: Claude Code nằm trong docker volume olympus-claude-code, mount read-only ở
#      /opt/harness và thêm vào đầu PATH (platform cũng gắn harness từ ngoài vào, không cài bằng Dockerfile);
#      agent chạy bằng user model (uid 1000, HOME=/home/model) như trên platform;
#      mạng: container nằm trong network nội bộ không có đường ra, chỉ gọi được api.anthropic.com qua proxy
#      olympus-egress (platform: HTTP(S)_PROXY tới model gateway, mọi host khác bị Forbidden). --open-network bỏ giới hạn này;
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
MODEL="sonnet[1m]"; TIMEOUT_MIN=180; MAX_TURNS=1000; THRESHOLD=500000; OPEN_NET=0; UPDATE_HARNESS=0
while [ $# -gt 0 ]; do case "$1" in
  --model) MODEL="$2"; shift 2 ;;
  --timeout-min) TIMEOUT_MIN="$2"; shift 2 ;;
  --max-turns) MAX_TURNS="$2"; shift 2 ;;
  --threshold) THRESHOLD="$2"; shift 2 ;;
  --open-network) OPEN_NET=1; shift ;;
  --update-harness) UPDATE_HARNESS=1; shift ;;
  *) echo "tham số lạ: $1" >&2; exit 2 ;; esac; done

# Git Bash trên Windows: dùng đường dẫn dạng C:/... vì MSYS_NO_PATHCONV tắt chuyển đổi /c/...
wpwd() { pwd -W 2>/dev/null || pwd; }
HERE="$(cd "$(dirname "$0")" && wpwd)"
TASK="$(cd "$TASK" && wpwd)"; REPO="$(cd "$REPO" && wpwd)"
. "$HERE/../../_shared/task_files.sh"; S="$(task_files_dir "$TASK")"   # pushed files: <task>/submission
for f in task.json description.md Dockerfile; do [ -s "$S/$f" ] || { echo "thiếu $S/$f" >&2; exit 2; }; done
[ -n "${ANTHROPIC_API_KEY:-}${CLAUDE_CODE_OAUTH_TOKEN:-}" ] || { echo "chưa có ANTHROPIC_API_KEY hoặc CLAUDE_CODE_OAUTH_TOKEN trong môi trường" >&2; exit 2; }
grep -qE '"githubCommitHash" *: *"[0-9a-f]{40}"' "$S/task.json" || { echo "task.json thiếu githubCommitHash" >&2; exit 2; }

slug=$(basename "$TASK" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9\n-' '-')
C="rollout-$slug-$$"
HVOL=olympus-claude-code; NET=olympus-rollout-int; PROXY=olympus-egress
OUT="$TASK/rollouts/$(date +%Y%m%d-%H%M%S)"; mkdir -p "$OUT"
log() { echo "[$(date +%H:%M:%S)] $*" | tee -a "$OUT/summary.txt"; }

# --- prompt -------------------------------------------------------------------
TPL="$HERE/../prompt_template.md"
if [ -s "$TPL" ] && grep -q '{{DESCRIPTION}}' "$TPL"; then
  node -e 'const fs=require("fs");const [t,d]=process.argv.slice(1);process.stdout.write(fs.readFileSync(t,"utf8").replace("{{DESCRIPTION}}",fs.readFileSync(d,"utf8").trim()))' "$TPL" "$S/description.md" > "$OUT/prompt.md"
  [ -f "$TPL.verified" ] || log "CẢNH BÁO: prompt_template.md chưa được lấy từ trajectory thật của platform (chạy capture_prompt.js)"
else
  cp "$S/description.md" "$OUT/prompt.md"; log "CẢNH BÁO: không có prompt_template.md, dùng nguyên description"
fi

# --- image của task (một image duy nhất, dùng chung với task-generator (tự kiểm) và fp-check) -------------
cleanup() { docker rm -f "$C" >/dev/null 2>&1; }; trap cleanup EXIT
IMG=$(bash "$HERE/../../_shared/task_image.sh" "$TASK" --repo "$REPO" 2> "$OUT/build.log") || { cat "$OUT/build.log"; log "image task FAIL (xem build.log, $TASK/image-build.log)"; exit 1; }
cp "$TASK/image.json" "$OUT/image.json"
log "image $IMG ($(docker image inspect --format '{{.Id}}' "$IMG" | cut -c8-19))"

# --- harness: Claude Code trong volume, không nằm trong image -------------------------
if [ "$UPDATE_HARNESS" = 1 ] || ! docker run --rm -v "$HVOL:/opt/harness:ro" "$IMG" test -x /opt/harness/bin/claude >/dev/null 2>&1; then
  log "cài Claude Code vào volume $HVOL"
  docker run --rm --user root -e HOME=/opt/harness/home -v "$HVOL:/opt/harness" "$IMG" bash -c '
    set -e; rm -rf /opt/harness/home /opt/harness/bin; mkdir -p /opt/harness/home /opt/harness/bin
    curl -fsSL https://claude.ai/install.sh | bash >/dev/null
    ln -sf "$(readlink -f /opt/harness/home/.local/bin/claude)" /opt/harness/bin/claude
    chmod -R a+rX /opt/harness; /opt/harness/bin/claude --version' >> "$OUT/build.log" 2>&1 || { log "cài Claude Code FAIL (xem build.log)"; exit 1; }
fi
log "harness: $(docker run --rm -v "$HVOL:/opt/harness:ro" "$IMG" /opt/harness/bin/claude --version 2>/dev/null)"

# --- mạng: network nội bộ + proxy chỉ cho phép API --------------------------------------
NETARGS=(); PROXYENV=()
if [ "$OPEN_NET" = 1 ]; then
  log "CẢNH BÁO: --open-network, agent có mạng đầy đủ (khác platform)"
else
  docker network inspect "$NET" >/dev/null 2>&1 || docker network create --internal "$NET" >/dev/null || { log "không tạo được network $NET"; exit 1; }
  docker build -q -t "$PROXY" "$HERE/../egress" >> "$OUT/build.log" 2>&1 || { log "build proxy FAIL (xem build.log)"; exit 1; }
  if [ "$(docker inspect -f '{{.Image}}' "$PROXY" 2>/dev/null)" != "$(docker image inspect -f '{{.Id}}' "$PROXY")" ]; then
    docker rm -f "$PROXY" >/dev/null 2>&1
    docker run -d --name "$PROXY" --restart unless-stopped "$PROXY" >/dev/null && docker network connect "$NET" "$PROXY" \
      || { log "không chạy được proxy $PROXY"; exit 1; }
  fi
  [ "$(docker inspect -f '{{.State.Running}}' "$PROXY")" = true ] || docker start "$PROXY" >/dev/null
  NETARGS=(--network "$NET")
  for v in HTTPS_PROXY HTTP_PROXY https_proxy http_proxy; do PROXYENV+=(-e "$v=http://$PROXY:8888"); done
  PROXYENV+=(-e "NO_PROXY=localhost,127.0.0.1,::1" -e "no_proxy=localhost,127.0.0.1,::1")
  log "mạng: chỉ api.anthropic.com qua proxy $PROXY"
fi

# --- agent run ------------------------------------------------------------------
# Docker Desktop VM here has ~4GB: an uncapped build/test inside the container can kill the whole engine.
# Override with ROLLOUT_MEMORY=0 to disable the cap.
MEMARGS=(); [ "${ROLLOUT_MEMORY:-3g}" != 0 ] && MEMARGS=(--memory "${ROLLOUT_MEMORY:-3g}" --memory-swap "${ROLLOUT_MEMORY:-3g}")
# ROLLOUT_CPUS=4: giới hạn CPU, để chạy 2 rollout song song (mỗi cái một nửa máy)
[ -n "${ROLLOUT_CPUS:-}" ] && MEMARGS+=(--cpus "$ROLLOUT_CPUS")
docker run -d --name "$C" "${NETARGS[@]}" "${MEMARGS[@]}" -v "$HVOL:/opt/harness:ro" --user root "$IMG" sleep infinity >/dev/null || { log "không chạy được container"; exit 1; }
docker exec -u root "$C" sh -c 'id model >/dev/null 2>&1 || useradd -m -u 1000 model 2>/dev/null || useradd -m model; chown -R model /app' \
  || { log "không tạo được user model"; exit 1; }
# như platform: commit "pre-agent baseline" trên commit đã pin (gồm cả thứ bước build để lại trong /app),
# để agent bắt đầu với `git status` sạch và workspace.diff chỉ là thay đổi của agent
docker exec -u model -w /app -e HOME=/home/model "$C" sh -c 'git add -A && git -c user.name=olympus -c user.email=olympus@localhost commit -q --allow-empty -m "pre-agent baseline"' \
  || { log "không tạo được commit pre-agent baseline"; exit 1; }
IPATH=$(docker image inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$IMG" | sed -n 's/^PATH=//p' | tr -d '\r')
AENV=(-u model -w /app -e HOME=/home/model -e "PATH=/opt/harness/bin:${IPATH:-/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin}"
      -e IS_SANDBOX=1 -e DISABLE_AUTOUPDATER=1 -e DISABLE_TELEMETRY=1 -e CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1
      -e ANTHROPIC_API_KEY -e CLAUDE_CODE_OAUTH_TOKEN "${PROXYENV[@]}")
log "agent: claude -p --model $MODEL, user model, tối đa $TIMEOUT_MIN phút, $MAX_TURNS turn"
start=$(date +%s); since=$(date -u +%Y-%m-%dT%H:%M:%SZ)
# Agent chạy tách hẳn trong container (exec -d), output ghi vào /tmp trong container. Host chỉ theo dõi:
# nếu kết nối docker CLI ↔ engine bị ngắt (2026-12-18: hai rollout bị cắt cùng lúc ở phút 30 vì client
# `docker exec -i` rớt trong khi agent vẫn chạy), run vẫn tiếp tục và host đọc lại ở vòng sau.
docker cp "$OUT/prompt.md" "$C:/tmp/agent-prompt.md" && docker exec -u root "$C" chmod 644 /tmp/agent-prompt.md \
  || { log "không chép được prompt vào container"; exit 1; }
docker exec -d "${AENV[@]}" "$C" sh -c 'claude -p --model "$1" --output-format stream-json --verbose \
  --dangerously-skip-permissions --disallowedTools WebFetch WebSearch --max-turns "$2" \
  < /tmp/agent-prompt.md > /tmp/agent-stream.jsonl 2> /tmp/agent.stderr; echo $? > /tmp/agent.rc' sh "$MODEL" "$MAX_TURNS" \
  || { log "không chạy được agent"; exit 1; }
deadline=$(( start + TIMEOUT_MIN * 60 )); fails=0; rc=""
while :; do
  sleep 30
  if [ "$(docker inspect -f '{{.State.Running}}' "$C" 2>/dev/null)" != true ]; then
    fails=$((fails + 1)); [ $fails -ge 20 ] && { log "container không còn chạy"; rc=125; break; }; continue
  fi
  fails=0
  docker cp "$C:/tmp/agent-stream.jsonl" "$OUT/stream.jsonl" 2>/dev/null
  if docker exec "$C" test -f /tmp/agent.rc 2>/dev/null; then rc=$(docker exec "$C" cat /tmp/agent.rc 2>/dev/null | tr -d '\r\n'); break; fi
  if [ "$(date +%s)" -ge "$deadline" ]; then
    log "hết $TIMEOUT_MIN phút: dừng agent"; docker exec -u root "$C" pkill -f "claude -p" 2>/dev/null; sleep 10; rc=124; break
  fi
done
docker cp "$C:/tmp/agent-stream.jsonl" "$OUT/stream.jsonl" 2>/dev/null
docker exec "$C" cat /tmp/agent.stderr >> "$OUT/agent.stderr" 2>/dev/null
log "agent kết thúc, exit=${rc:-?}, $(( ($(date +%s) - start) / 60 )) phút"
if [ "$OPEN_NET" != 1 ]; then
  docker logs --since "$since" "$PROXY" > "$OUT/egress.log" 2>&1
  log "proxy: $(grep -ciE 'denied|filtered|forbidden' "$OUT/egress.log" || true) request ra ngoài bị chặn (xem egress.log)"
fi

# --- thay đổi của agent (để xem agent làm gì; không chấm) -----------------------------
docker exec -u model -w /app "$C" sh -c 'git add -A >/dev/null 2>&1; git diff --cached --stat; git diff --cached --binary' > "$OUT/workspace.diff"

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
