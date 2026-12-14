FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# The containers run with --network none and test.sh runs Maven with -o, so
# every artifact is fetched here: project dependencies and build plugins, the
# surefire tree reporter (a plugin dependency go-offline skips) and the JUnit
# Platform provider and launcher that surefire resolves when tests start. The
# local repository lives outside /root so that an unprivileged user can read it.
ENV MAVEN_ARGS="-Dmaven.repo.local=/opt/maven-repository"
RUN java -version && mvn -v && python3 --version
RUN mvn -B -q dependency:go-offline \
 && mvn -B -q dependency:get -Dartifact=me.fabriciorby:maven-surefire-junit5-tree-reporter:1.5.1 \
 && mvn -B -q dependency:get -Dartifact=org.apache.maven.surefire:surefire-junit-platform:3.6.1 \
 && mvn -B -q dependency:get -Dartifact=org.junit.platform:junit-platform-launcher:6.1.3 \
 && mvn -B -q -DskipTests test-compile \
 && rm -rf target \
 && chmod -R a+rwX /opt/maven-repository

# Many sources in this repository are committed with CRLF line endings; let
# git apply match patch context regardless of line-ending differences.
RUN git config --system apply.ignoreWhitespace change

CMD ["/bin/bash"]
