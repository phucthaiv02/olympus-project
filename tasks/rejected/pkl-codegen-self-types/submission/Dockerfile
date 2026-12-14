FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# Pkl's build compiles and tests with an Eclipse Adoptium (Temurin) JDK 25 toolchain. The base image
# ships one in /opt/jdk-25: run Gradle on it, register it as the only toolchain location and turn off
# toolchain auto-provisioning, which would need network access.
ENV JAVA_HOME=/opt/jdk-25
ENV PATH=/opt/jdk-25/bin:$PATH
RUN test -x /opt/jdk-25/bin/javac \
  && grep -q 'IMPLEMENTOR="Eclipse Adoptium"' /opt/jdk-25/release \
  && grep -q 'JAVA_VERSION="25' /opt/jdk-25/release \
  && printf '%s\n' \
    'org.gradle.java.installations.auto-download=false' \
    'org.gradle.java.installations.auto-detect=false' \
    'org.gradle.java.installations.paths=/opt/jdk-25' \
    >> "$GRADLE_USER_HOME/gradle.properties"

# Fetch the Gradle distribution, build plugins and all dependencies, and compile the code generator
# and config modules together with their test sources, so that the offline container only has to
# run the tests.
# The init script resolves the test runtime classpaths, whose jars are otherwise only fetched when the
# tests start.
RUN printf '%s\n' \
    'allprojects {' \
    '  tasks.register("resolveTestRuntimeClasspath") {' \
    '    val classpath = configurations.findByName("testRuntimeClasspath")' \
    '    doLast { classpath?.files }' \
    '  }' \
    '}' > /tmp/resolve-test-runtime.init.gradle.kts \
  && ./gradlew --no-daemon --init-script /tmp/resolve-test-runtime.init.gradle.kts \
    :pkl-codegen-java:testClasses :pkl-codegen-kotlin:testClasses \
    :pkl-config-java:testClasses :pkl-config-kotlin:testClasses \
    :pkl-codegen-java:resolveTestRuntimeClasspath :pkl-codegen-kotlin:resolveTestRuntimeClasspath \
    :pkl-config-java:resolveTestRuntimeClasspath :pkl-config-kotlin:resolveTestRuntimeClasspath \
  && rm /tmp/resolve-test-runtime.init.gradle.kts \
  && chmod -R a+rwX /app "$GRADLE_USER_HOME"

# Keep the Gradle daemon registry out of the shared Gradle home, so that Gradle also runs for users
# other than root (it restricts the registry directory to its owner).
ENV GRADLE_OPTS="-Dorg.gradle.daemon.registry.base=/tmp/gradle-daemon"

CMD ["/bin/bash"]
