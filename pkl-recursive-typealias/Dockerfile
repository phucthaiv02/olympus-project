FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# Pkl's build compiles and tests with an Eclipse Adoptium (Temurin) JDK 25 toolchain. The base image
# ships one in /opt/jdk-25: run Gradle on it, register it as the only toolchain location and turn off
# toolchain auto-provisioning, which would need network access. Gradle's own heap and the number of
# workers are capped, and Kotlin compiles inside the Gradle process, so that the build and the tests
# fit in a small container.
ENV JAVA_HOME=/opt/jdk-25
ENV PATH=/opt/jdk-25/bin:$PATH
RUN test -x /opt/jdk-25/bin/javac \
  && grep -q 'IMPLEMENTOR="Eclipse Adoptium"' /opt/jdk-25/release \
  && grep -q 'JAVA_VERSION="25' /opt/jdk-25/release \
  && printf '%s\n' \
    'org.gradle.java.installations.auto-download=false' \
    'org.gradle.java.installations.auto-detect=false' \
    'org.gradle.java.installations.paths=/opt/jdk-25' \
    'org.gradle.jvmargs=-Xmx1g -XX:MaxMetaspaceSize=512m' \
    'org.gradle.workers.max=2' \
    'kotlin.compiler.execution.strategy=in-process' \
    >> "$GRADLE_USER_HOME/gradle.properties"

# Fetch the Gradle distribution, build plugins and all dependencies, and build everything the pkl-core
# test task depends on (main and test classes, generated sources, test fixtures), so that the offline
# container only has to run the tests.
# The init script registers a task that runs the dependencies of the test task without running the
# tests, and resolves the test runtime classpath, whose jars are otherwise only fetched when the tests
# start.
RUN printf '%s\n' \
    'allprojects {' \
    '  tasks.register("prepareOfflineTest") {' \
    '    dependsOn(provider { tasks.findByName("test")?.taskDependencies?.getDependencies(null) ?: emptySet<Task>() })' \
    '    val classpath = configurations.findByName("testRuntimeClasspath")' \
    '    doLast { classpath?.files }' \
    '  }' \
    '}' > /tmp/prepare-test.init.gradle.kts \
  && ./gradlew --no-daemon --init-script /tmp/prepare-test.init.gradle.kts :pkl-core:prepareOfflineTest \
  && rm /tmp/prepare-test.init.gradle.kts \
  && chmod -R a+rwX /app "$GRADLE_USER_HOME"

# Keep the Gradle daemon registry out of the shared Gradle home, so that Gradle also runs for users
# other than root (it restricts the registry directory to its owner).
ENV GRADLE_OPTS="-Dorg.gradle.daemon.registry.base=/tmp/gradle-daemon"

CMD ["/bin/bash"]
