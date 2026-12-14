#!/usr/bin/env bash
# One Docker image per task version, shared by every skill that runs code (task-generator self-check, fp-check, local-rollout),
# the same way the platform builds one image and uses it for the checks and every agent rollout.
#
# usage: task_image.sh <task-dir> [--repo <clone>] [--pull]
#   <task-dir>  task folder; Dockerfile and task.json (githubCommitHash) are read from <task-dir>/submission/ if it exists
#   --repo      the repo clone to build from (default: the first <task-dir>/*/.git)
#   --pull      pull the base image again before computing the key (base images are :latest)
# stdout: the image tag, nothing else. Progress goes to stderr. Writes <task-dir>/image.json and,
# when it builds, <task-dir>/image-build.log.
#
# The tag is olympus-task-<slug>:<key>, key = hash(build policy, commit, Dockerfile, base image id).
# Same key: the existing image is reused, nothing is rebuilt. Dockerfile, commit or base image changed:
# a new image is built and the older images of the same task are removed, so no script can run on a stale image.
#
# Build context, as the platform has it (platform rollouts show `git log` = "pre-agent baseline" on top of the pinned
# commit and nothing older, detached HEAD, clean `git status`): a shallow clone of exactly the pinned commit, with
# submodules, made on Linux. `docker build` runs inside the olympus-image-builder container (docker CLI + git, talking
# to the host daemon through the socket), so the context keeps LF line endings, real file modes and symlinks; a clone
# made on the Windows host gets CRLF (core.autocrlf=true) and every file executable.
# /app keeps .git and every tracked file: the repo's own .dockerignore is overridden by an empty Dockerfile-specific
# ignore file (the Dockerfile stays outside the context, so it does not land in /app). Platform linux/amd64.
# The "pre-agent baseline" commit is made when a container starts (local-rollout), not in the image.
set -uo pipefail
POLICY="task-image-v3 shallow-linux-clone-at-commit submodules no-dockerignore linux/amd64"
HERE="$(cd "$(dirname "$0")" && { pwd -W 2>/dev/null || pwd; })"
BUILDER=olympus-image-builder

log() { echo "[task_image] $*" >&2; }
die() { log "$*"; exit 2; }
wpath() { (cd "$1" 2>/dev/null && { pwd -W 2>/dev/null || pwd; }); }   # C:/... on Git Bash, works with or without MSYS_NO_PATHCONV

D="${1:?usage: task_image.sh <task-dir> [--repo <clone>] [--pull]}"; shift
REPO=""; PULL=0
while [ $# -gt 0 ]; do case "$1" in
  --repo) REPO="$2"; shift 2;;
  --pull) PULL=1; shift;;
  *) die "unknown arg $1";; esac; done
D="$(wpath "$D")" || die "no task dir"
. "$HERE/task_files.sh"; S="$(task_files_dir "$D")"   # pushed files live in <task>/submission
[ -s "$S/Dockerfile" ] || die "missing $S/Dockerfile"
if [ -z "$REPO" ]; then
  r=$(cd "$D" && ls -d */.git 2>/dev/null | head -1)
  [ -n "$r" ] || die "no repo clone in $D (pass --repo)"
  REPO="$D/${r%/.git}"
fi
REPO="$(wpath "$REPO")" || die "repo clone not found"

sha=""
[ -s "$S/task.json" ] && sha=$(tr -d '\r\n' < "$S/task.json" | grep -oE '"githubCommitHash" *: *"[0-9a-f]{40}"' | grep -oE '[0-9a-f]{40}')
if [ -z "$sha" ]; then sha=$(git -C "$REPO" rev-parse HEAD) || die "cannot read HEAD of $REPO"; log "no githubCommitHash in task.json, using clone HEAD $sha"; fi
git -C "$REPO" cat-file -e "$sha^{commit}" 2>/dev/null || die "commit $sha is not in $REPO (fetch it first)"

base=$(tr -d '\r' < "$S/Dockerfile" | awk 'toupper($1)=="FROM"{for(i=2;i<=NF;i++) if ($i !~ /^--/) {print $i; exit}}')
[ -n "$base" ] || die "no FROM in Dockerfile"
if [ "$PULL" = 1 ] || ! docker image inspect "$base" >/dev/null 2>&1; then
  log "pull $base"; docker pull -q --platform linux/amd64 "$base" >&2 || die "cannot pull $base"
fi
base_id=$(docker image inspect --format '{{.Id}}' "$base") || die "cannot inspect $base"
df_hash=$(tr -d '\r' < "$S/Dockerfile" | sha256sum | cut -c1-64)
key=$(printf '%s\n%s\n%s\n%s\n' "$POLICY" "$sha" "$df_hash" "$base_id" | sha256sum | cut -c1-12)
slug=$(basename "$D" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9\n-' '-')
REPO_NAME="olympus-task-$slug"; TAG="$REPO_NAME:$key"

if docker image inspect "$TAG" >/dev/null 2>&1; then
  log "reuse $TAG (Dockerfile, commit and base image unchanged)"
else
  log "build $TAG (commit ${sha:0:12})"
  docker image inspect "$BUILDER" >/dev/null 2>&1 || docker build -q -t "$BUILDER" "$HERE/builder" >&2 || die "cannot build $BUILDER"
  if ! MSYS_NO_PATHCONV=1 docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
       -v "$REPO:/src:ro" -v "$S/Dockerfile:/in/Dockerfile:ro" \
       -e SHA="$sha" -e TAG="$TAG" -e SLUG="$slug" -e DFH="$df_hash" "$BUILDER" bash -c '
    set -e; git config --global --add safe.directory "*"; git config --global core.autocrlf false
    git init -q /w; cd /w
    git fetch -q --depth 1 file:///src "$SHA"; git -c advice.detachedHead=false checkout -q FETCH_HEAD
    if [ -f .gitmodules ]; then git submodule update --init --recursive --depth 1 -q || git submodule update --init --recursive -q; fi
    [ -z "$(git status --porcelain)" ] || { echo "clone not clean after checkout"; git status --short | head; exit 1; }
    echo "context: $(git rev-parse HEAD), $(git rev-list --count HEAD) commit(s), $(git ls-files | wc -l) files"
    mkdir /df; cp /in/Dockerfile /df/Dockerfile; : > /df/Dockerfile.dockerignore
    docker build -q --platform linux/amd64 --label "olympus.task=$SLUG" --label "olympus.commit=$SHA" \
      --label "olympus.dockerfile=$DFH" -f /df/Dockerfile -t "$TAG" /w' > "$D/image-build.log" 2>&1; then
    tail -20 "$D/image-build.log" >&2; die "docker build FAILED, see $D/image-build.log"
  fi
  # only the current version is valid: drop the task's older images (an image still used by a container stays)
  docker images "$REPO_NAME" --format '{{.Repository}}:{{.Tag}}' | grep -vxF "$TAG" | while read -r old; do
    docker rmi "$old" >/dev/null 2>&1 && log "removed stale $old"
  done
fi

id=$(docker image inspect --format '{{.Id}}' "$TAG")
cat > "$D/image.json" <<EOF
{
  "tag": "$TAG",
  "image_id": "$id",
  "commit": "$sha",
  "dockerfile_sha256": "$df_hash",
  "base_image": "$base",
  "base_image_id": "$base_id",
  "policy": "$POLICY",
  "checked_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
}
EOF
echo "$TAG"
