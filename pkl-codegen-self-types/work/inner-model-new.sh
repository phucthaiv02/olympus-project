set -u
cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch && git apply /patches/solution.patch || exit 97
ulimit -s unlimited
export GRADLE_OPTS="-Dorg.gradle.daemon.registry.base=/tmp/gradle-daemon"
./test.sh --output_path /tmp/x.xml new > /tmp/log 2>&1; echo rc=$?
grep -E "What went wrong|FAILED|BUILD|Could not" /tmp/log | head
grep -o 'tests="[0-9]*" skipped="[0-9]*" failures="[0-9]*" errors="[0-9]*"' /tmp/x.xml
