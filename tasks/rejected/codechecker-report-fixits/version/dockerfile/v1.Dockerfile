FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app

COPY . .

# Runtime dependencies of the analyzer and the report converter, and the
# test runner. The analyzers themselves (clang, clang-tidy, ...) are not
# needed: the reports are read from existing analyzer output files.
RUN pip install --no-cache-dir \
    lxml==6.0.2 \
    portalocker==3.2.0 \
    psutil==7.1.3 \
    PyYAML==6.0.3 \
    sarif-tools==3.0.5 \
    multiprocess==0.70.18 \
    setuptools==80.9.0 \
    semver==3.0.4 \
    argcomplete==3.6.3 \
    prettytable==3.17.0 \
    pytest==9.0.2

# The CodeMirror files of the HTML output of the report converter, and the
# report converter itself as an editable install.
RUN make -C /app/tools/report-converter dep \
    && pip install --no-cache-dir --no-deps -e /app/tools/report-converter

# The CodeChecker package layout (build/CodeChecker) as "make package" lays
# it out, with the Python packages linked to the sources so that changes in
# the source tree take effect without rebuilding the package.
RUN set -e; \
    PKG=/app/build/CodeChecker; \
    mkdir -p $PKG/bin $PKG/lib/python3; \
    cp -r /app/config $PKG/config; \
    cp -r /app/analyzer/config/* $PKG/config/; \
    git config --system --add safe.directory /app; \
    python /app/scripts/build/extend_version_file.py -r /app \
        $PKG/config/analyzer_version.json; \
    cp /app/bin/CodeChecker $PKG/bin/CodeChecker; \
    cp /app/LICENSE.TXT $PKG/; \
    cd $PKG/lib/python3; \
    ln -s /app/codechecker_common codechecker_common; \
    ln -s /app/analyzer/codechecker_analyzer codechecker_analyzer; \
    ln -s /app/tools/report-converter/codechecker_report_converter \
        codechecker_report_converter; \
    ln -s /app/tools/tu_collector/tu_collector tu_collector; \
    ln -s /app/tools/bazel/bazel_compile_commands bazel_compile_commands; \
    ln -s /app/analyzer/tools/statistics_collector/codechecker_statistics_collector \
        codechecker_statistics_collector; \
    ln -s /app/analyzer/tools/merge_clang_extdef_mappings/codechecker_merge_clang_extdef_mappings \
        codechecker_merge_clang_extdef_mappings; \
    cd $PKG/bin; \
    ln -s ../lib/python3/codechecker_report_converter/cli.py report-converter; \
    chmod a+x /app/tools/report-converter/codechecker_report_converter/cli.py

ENV PATH=/app/build/CodeChecker/bin:$PATH

# The tests may run as a non-root user.
RUN chmod -R a+rwX /app

CMD ["/bin/bash"]
