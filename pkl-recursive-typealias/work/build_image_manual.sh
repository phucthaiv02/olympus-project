#!/usr/bin/env bash
# Builds the task image the way the Dockerfile does, but as a memory-capped `docker run` + `docker commit`,
# because a BuildKit build of pkl-core (no memory cap) took down the shared Docker Desktop VM twice.
# Usage: build_image_manual.sh <tag>
set -euo pipefail
TAG=$1
TD=/c/Users/phuct/Desktop/olympus-project/pkl-recursive-typealias
SHA=a094178eea613711f850db40878d0c379eb724d3
REPO_W=$(cd "$TD/pkl" && pwd -W)
NAME=pkl-rta-imgbuild
docker rm -f "$NAME" >/dev/null 2>&1 || true
MSYS_NO_PATHCONV=1 docker run --name "$NAME" --memory 2500m --memory-swap 2500m -w /app \
  -v "$REPO_W:/src:ro" public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest bash -c '
set -e
git config --global --add safe.directory "*"; git config --global core.autocrlf false
cd /app; git init -q .; git fetch -q --depth 1 file:///src '"$SHA"'; git -c advice.detachedHead=false checkout -q FETCH_HEAD
git config --global --unset-all safe.directory || true
export JAVA_HOME=/opt/jdk-25 PATH=/opt/jdk-25/bin:$PATH
test -x /opt/jdk-25/bin/javac \
  && grep -q "IMPLEMENTOR=\"Eclipse Adoptium\"" /opt/jdk-25/release \
  && grep -q "JAVA_VERSION=\"25" /opt/jdk-25/release \
  && printf "%s\n" \
    "org.gradle.java.installations.auto-download=false" \
    "org.gradle.java.installations.auto-detect=false" \
    "org.gradle.java.installations.paths=/opt/jdk-25" \
    "org.gradle.jvmargs=-Xmx1g -XX:MaxMetaspaceSize=512m" \
    "org.gradle.workers.max=2" \
    "kotlin.compiler.execution.strategy=in-process" \
    >> "$GRADLE_USER_HOME/gradle.properties"
printf "%s\n" \
    "allprojects {" \
    "  tasks.register(\"prepareOfflineTest\") {" \
    "    dependsOn(provider { tasks.findByName(\"test\")?.taskDependencies?.getDependencies(null) ?: emptySet<Task>() })" \
    "    val classpath = configurations.findByName(\"testRuntimeClasspath\")" \
    "    doLast { classpath?.files }" \
    "  }" \
    "}" > /tmp/prepare-test.init.gradle.kts
./gradlew --no-daemon --init-script /tmp/prepare-test.init.gradle.kts :pkl-core:prepareOfflineTest
rm /tmp/prepare-test.init.gradle.kts
chmod -R a+rwX /app "$GRADLE_USER_HOME"
' 2>&1 | tail -40
docker commit --change 'ENV JAVA_HOME=/opt/jdk-25' --change 'ENV PATH=/opt/jdk-25/bin:/usr/local/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin' \
  --change 'ENV GRADLE_OPTS=-Dorg.gradle.daemon.registry.base=/tmp/gradle-daemon' \
  --change 'WORKDIR /app' --change 'CMD ["/bin/bash"]' "$NAME" "$TAG"
docker rm -f "$NAME" >/dev/null
echo "built $TAG"
