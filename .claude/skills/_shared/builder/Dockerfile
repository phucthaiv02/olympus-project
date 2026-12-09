# Runs `docker build` for task images from inside Linux (talks to the host daemon through the mounted socket),
# so the build context is a Linux clone: LF line endings, real file modes, symlinks. See ../task_image.sh.
FROM docker:28-cli
RUN apk add --no-cache git bash
