#!/usr/bin/env bash
# continues build_image_manual.sh from the committed stage-1 container (git checkout + gradle.properties + downloads done)
set -uo pipefail
TAG=$1
NAME=pkl-rta-imgbuild2
docker rm -f $NAME >/dev/null 2>&1
MSYS_NO_PATHCONV=1 docker run --name $NAME --memory 2500m --memory-swap 2500m -w /app pkl-rta-stage1 bash -c '
set -e
export JAVA_HOME=/opt/jdk-25 PATH=/opt/jdk-25/bin:$PATH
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
rc=${PIPESTATUS[0]}
[ $rc = 0 ] || { echo "stage2 failed rc=$rc"; exit $rc; }
docker commit --change 'ENV JAVA_HOME=/opt/jdk-25' --change 'ENV PATH=/opt/jdk-25/bin:/usr/local/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin' \
  --change 'ENV GRADLE_OPTS=-Dorg.gradle.daemon.registry.base=/tmp/gradle-daemon' \
  --change 'WORKDIR /app' --change 'CMD ["/bin/bash"]' $NAME "$TAG"
docker rm -f $NAME >/dev/null
echo "built $TAG"
