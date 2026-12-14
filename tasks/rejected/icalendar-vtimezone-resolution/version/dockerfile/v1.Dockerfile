FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app

COPY . .

# Runtime dependencies of icalendar and the test dependencies of its
# "test" dependency group, pinned. pytz is the second timezone provider
# that the test suite runs every timezone test with.
RUN pip install --no-cache-dir \
    python-dateutil==4.0.0 \
    tzdata==2026.6 \
    pytz==2026.6 \
    typing-extensions==4.16.0 \
    hypothesis==6.170.35 \
    pytest==9.2.0

# hatch-vcs reads the version from git; the build context may not contain
# the git history, so the version is given explicitly.
RUN SETUPTOOLS_SCM_PRETEND_VERSION=8.0.0a2.dev0 \
    pip install --no-cache-dir --no-deps -e . \
    && python -c "import icalendar, pytz, dateutil, zoneinfo; zoneinfo.ZoneInfo('Europe/Berlin')"

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app

CMD ["/bin/bash"]
