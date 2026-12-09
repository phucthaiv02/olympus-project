FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# Manifold's compiler plugin builds against the JDK 8 compiler internals (tools.jar) and its CI builds and tests
# with JDK 8; the base image only ships JDK 17 and 25. Install a pinned Eclipse Temurin JDK 8 and use it for Maven.
RUN curl -fsSL -o /tmp/jdk8.tar.gz \
      https://github.com/adoptium/temurin8-binaries/releases/download/jdk8u432-b06/OpenJDK8U-jdk_x64_linux_hotspot_8u432b06.tar.gz \
  && echo "abaaa90deadf51bd28921453baf2992b3dff6171bb7142f5bdd14ef269f7b245  /tmp/jdk8.tar.gz" | sha256sum -c - \
  && mkdir -p /opt/jdk8 \
  && tar xzf /tmp/jdk8.tar.gz -C /opt/jdk8 --strip-components=1 \
  && rm /tmp/jdk8.tar.gz \
  && /opt/jdk8/bin/javac -version

ENV JAVA_HOME=/opt/jdk8
ENV PATH=/opt/jdk8/bin:$PATH
# Shared local Maven repository, usable by any user; javadoc and source jars are not needed to build or test.
ENV MAVEN_ARGS="-Dmaven.repo.local=/opt/m2 -Dmaven.javadoc.skip=true -Dmaven.source.skip=true"

# Fetch all plugins and dependencies, build and install the compiler plugin modules and compile the
# extension, optional parameters and tuple test modules, so the offline container only runs tests.
# The surefire JUnit 4 provider is only resolved when tests run, so fetch it explicitly.
RUN mvn -B install -DskipTests \
      -pl manifold-deps-parent/manifold-params,manifold-deps-parent/manifold-tuple,manifold-deps-parent/manifold-params-test,manifold-deps-parent/manifold-ext-test,manifold-deps-parent/manifold-tuple-test \
      -am \
  && mvn -B -N dependency:get -Dartifact=org.apache.maven.surefire:surefire-junit4:2.20 \
  && chmod -R a+rwX /app /opt/m2

CMD ["/bin/bash"]
