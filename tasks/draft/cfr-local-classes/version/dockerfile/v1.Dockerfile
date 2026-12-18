FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

COPY . .

# CFR is built as Java 6 source (pom.xml javaVersion 1.6), which only JDK 8-11 javac accept; upstream CI
# builds with JDK 8. Install a pinned Eclipse Temurin JDK 8 and run Maven with it (JAVA_HOME).
RUN curl -fsSL -o /tmp/jdk8.tar.gz \
      https://github.com/adoptium/temurin8-binaries/releases/download/jdk8u432-b06/OpenJDK8U-jdk_x64_linux_hotspot_8u432b06.tar.gz \
  && echo "abaaa90deadf51bd28921453baf2992b3dff6171bb7142f5bdd14ef269f7b245  /tmp/jdk8.tar.gz" | sha256sum -c - \
  && mkdir -p /opt/jdk8 \
  && tar xzf /tmp/jdk8.tar.gz -C /opt/jdk8 --strip-components=1 \
  && rm /tmp/jdk8.tar.gz \
  && /opt/jdk8/bin/javac -version

# Maven runs on JDK 8 (JAVA_HOME). `java` and `javac` on PATH are JDK 25 (shipped in the base image at
# /opt/jdk-25): it compiles the Java programs whose class files are decompiled, recompiles the decompiled
# source and runs both. Shared local Maven repository usable by any user; offline by default.
ENV JAVA_HOME=/opt/jdk8
ENV PATH=/opt/jdk-25/bin:$PATH
ENV MAVEN_ARGS="-Dmaven.repo.local=/opt/m2 -Dgpg.skip=true -Dmaven.javadoc.skip=true -Dmaven.source.skip=true"
ENV MAVEN_OPTS="-Xmx768m"

# The git-commit-id plugin reads /app/.git, also when the container runs as a non-root user.
RUN git config --system --add safe.directory '*'

# Fetch every plugin and dependency the build and the decompilation tests need (one thread), build the jar,
# run the existing decompilation tests once so the JUnit 5 surefire provider is resolved, then check that
# an offline rebuild works.
RUN java -version && javac -version && mvn -v \
  && mvn -B -T 1 package -Dmaven.test.failure.ignore=true \
  && mvn -B -T 1 dependency:resolve-plugins dependency:resolve \
  && mvn -B -o -q -T 1 -DskipTests package \
  && ls target/cfr-*-SNAPSHOT.jar

# Smoke test: compile a small program that uses a local class with JDK 25 javac, decompile it with the
# freshly built jar, recompile the decompiled source and run both.
RUN mkdir -p /tmp/smoke/src /tmp/smoke/orig /tmp/smoke/dec /tmp/smoke/re \
  && printf '%s\n' \
       'public class Smoke {' \
       '  static String f(int p) { class Loc { int g() { return p * 2; } } return "v" + new Loc().g(); }' \
       '  public static void main(String[] a) { System.out.println(f(21)); }' \
       '}' > /tmp/smoke/src/Smoke.java \
  && javac -d /tmp/smoke/orig /tmp/smoke/src/Smoke.java \
  && java -jar target/cfr-*-SNAPSHOT.jar /tmp/smoke/orig/*.class --outputdir /tmp/smoke/dec \
  && javac -d /tmp/smoke/re $(find /tmp/smoke/dec -name '*.java') \
  && test "$(java -cp /tmp/smoke/orig Smoke)" = "$(java -cp /tmp/smoke/re Smoke)" \
  && rm -rf /tmp/smoke

# The tests and the agent may run as an unprivileged user (uid 1000, HOME=/home/model).
RUN mkdir -p /home/model && chmod -R a+rwX /app /opt/m2 /home/model

CMD ["/bin/bash"]
