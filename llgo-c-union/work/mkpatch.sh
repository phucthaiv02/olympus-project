#!/bin/sh
# Writes test.patch and solution.patch for the worktree against the pinned commit.
set -e
cd "$(dirname "$0")/sol"
git add -A
git update-index --chmod=+x test.sh
git diff --cached --binary 03fc93dd4e8c0d1d71dffc53febdbbba601f461c -- test.sh test/cunion_4f7a > ../../test.patch
git diff --cached --binary 03fc93dd4e8c0d1d71dffc53febdbbba601f461c -- . ':(exclude)test.sh' ':(exclude)test/cunion_4f7a' > ../../solution.patch
git reset -q
