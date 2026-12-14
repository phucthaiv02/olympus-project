FROM public.ecr.aws/d3j8x8q7/olympus-base-jvm:latest

WORKDIR /app

# The base image provides JDK 17 and Maven 3.9.9; fail early if that changes.
RUN java -version && mvn -version

# Keep the local Maven repository outside of any home directory so that it is
# shared by whichever user runs the build and the tests.
RUN mkdir -p /opt/m2/repository \
 && sed -i 's|^\(\s*\)<!-- localRepository|\1<localRepository>/opt/m2/repository</localRepository>\n\1<!-- localRepository|' \
        /opt/apache-maven-3.9.9/conf/settings.xml \
 && grep -q '<localRepository>/opt/m2/repository</localRepository>' /opt/apache-maven-3.9.9/conf/settings.xml

COPY . .

# Resolve everything the core test module needs (the reactor modules it depends
# on, the build plugins and the JUnit Platform provider of surefire) so that the
# tests can be run offline.
RUN mvn -B -q -pl :thymeleaf-tests-core -am dependency:go-offline \
 && mvn -B -q dependency:get -Dartifact=org.apache.maven.surefire:surefire-junit-platform:3.6.1 \
 && mvn -B -q dependency:get -Dartifact=org.junit.platform:junit-platform-launcher:1.14.4

# Warm up the build: compile the main and test sources of the core test module
# and of the modules it depends on.
RUN mvn -B -q -pl :thymeleaf-tests-core -am process-test-classes \
 && chmod -R a+rwX /opt/m2 /app

CMD ["/bin/bash"]
