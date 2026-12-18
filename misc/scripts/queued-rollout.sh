#!/usr/bin/env bash
# Xếp hàng rollout local: chờ tới khi đang chạy < MAX_PARALLEL rollout (container rollout-*), rồi chạy run-rollout.sh
# với nửa tài nguyên máy (1800m RAM, 4 CPU). Nhiều lệnh chờ cùng lúc thì đi theo thứ tự vé trong misc/.rollout-queue/;
# đặt QUEUE_KEY nhỏ hơn để chen lên đầu hàng.
#   bash misc/scripts/queued-rollout.sh <task-dir> <repo-clone> [tham số thêm cho rollout.sh]
set -uo pipefail
cd "$(dirname "$0")/../.."   # gốc repo
MAX_PARALLEL=${MAX_PARALLEL:-2}
Q=misc/.rollout-queue; mkdir -p "$Q"
ticket="$Q/${QUEUE_KEY:-$(date +%s%N)}-$(basename "$1")"; touch "$ticket"
trap 'rm -f "$ticket"' EXIT
echo "[$(date +%H:%M:%S)] xếp hàng: $1"
while :; do
  first=$(ls "$Q" | grep -v '\.starting$' | sort | head -1)
  running=$(docker ps --filter name=rollout- -q | wc -l)
  starting=$(ls "$Q" 2>/dev/null | grep -c '\.starting$')
  if [ "$Q/$first" = "$ticket" ] && [ $((running + starting)) -lt "$MAX_PARALLEL" ]; then break; fi
  sleep 30
done
# giữ chỗ trong lúc build image / khởi động container (chưa có container rollout-*)
touch "$ticket.starting"; rm -f "$ticket"
( sleep 240; rm -f "$ticket.starting" ) &
trap 'rm -f "$ticket.starting"' EXIT
echo "[$(date +%H:%M:%S)] bắt đầu: $1"
ROLLOUT_MEMORY=${ROLLOUT_MEMORY:-1800m} ROLLOUT_CPUS=${ROLLOUT_CPUS:-4} \
  bash misc/scripts/run-rollout.sh "$1" "$2" --model "sonnet[1m]" --timeout-min 180 "${@:3}"
