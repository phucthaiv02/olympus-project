FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# Bytecoder builds with Java 8 to 20 (CI matrix 8, 11, 20; sources and targets 1.8). The base image's JDK 17
# and Maven 3.9.9 are used as they are. Node.js 24 from the base image runs the generated JavaScript and
# WebAssembly (Wasm GC is enabled by default in this version); the build fails early if it is ever missing.
RUN test -x /usr/bin/node && node --version && java -version && mvn -v

# Shared local Maven repository, readable and writable by any user (the agent runs as uid 1000 with
# HOME=/home/model); javadoc and source jars are not needed to build or test. Maven 3.9 reads MAVEN_ARGS.
ENV MAVEN_ARGS="-Dmaven.repo.local=/opt/m2 -Dmaven.javadoc.skip=true -Dmaven.source.skip=true"
ENV MAVEN_OPTS="-Xmx1g"

# Fetch every plugin and dependency, then build and install the class library, the compiler core and the
# command line compiler (cli/target/bytecoder-cli-0-SNAPSHOT-executable.jar) with their test classes, so
# that an offline container only rebuilds what changed. Single-threaded to keep the build light.
# The Selenium/Testcontainers based backend tests of the project need a browser container and are not
# run here; compiled programs are run with node directly.
# The checkout and the Maven repository are handed to uid 1000 (the non-root user that works in /app): Maven
# copies resources and jars with their timestamps, which only the owner of an existing target file may set, so
# an incremental `mvn install` by another user fails on files left by this build.
RUN mvn -B -T 1 install -DskipTests -pl cli -am \
  && mvn -B -T 1 dependency:go-offline -pl cli -am \
  && mvn -B -T 1 -N dependency:get -Dartifact=org.apache.maven.surefire:surefire-junit4:3.2.5 \
  && chown -R 1000:1000 /app /opt/m2 \
  && chmod -R a+rwX /app /opt/m2

CMD ["/bin/bash"]
