#!/usr/bin/env bash
# Nạp token rollout từ biến môi trường User của Windows (không in giá trị) rồi chạy rollout.sh
export CLAUDE_CODE_OAUTH_TOKEN="$(powershell.exe -NoProfile -Command "[Environment]::GetEnvironmentVariable('CLAUDE_CODE_OAUTH_TOKEN','User')" | tr -d '\r\n')"
cd /c/Users/phuct/Desktop/olympus-project
exec bash .claude/skills/local-rollout/scripts/rollout.sh "$@"
