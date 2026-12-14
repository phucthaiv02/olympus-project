FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app

COPY . .

# Brython runs in the browser; under Node.js it needs only a few browser
# globals. The base image ships Node.js 24 (nodesource package, /usr/bin/node);
# nothing is installed for it, and the build fails early if it is missing.
RUN test -x /usr/bin/node && /usr/bin/node --version

# Brython 3.15 follows CPython 3.15: CPython 3.15 is the reference to compare
# programs with, and scripts/make_dist.py (which regenerates brython.js and
# the other generated files) refuses to run with any other version. The base
# image has CPython 3.12 as python/python3; CPython 3.15.3 is built from the
# checksum-verified release tarball into /opt/python3.15 and is available as
# python3.15, leaving the base interpreter unchanged.
RUN curl -fsSL https://www.python.org/ftp/python/3.15.3/Python-3.15.3.tar.xz -o /tmp/Python-3.15.3.tar.xz \
    && echo "56662f9aa410e0477977b21dcda5f81884e5e0083c915e7259d2f4ccde4fb1a8  /tmp/Python-3.15.3.tar.xz" | sha256sum -c - \
    && mkdir /tmp/cpython && tar -C /tmp/cpython --strip-components=1 -xJf /tmp/Python-3.15.3.tar.xz \
    && cd /tmp/cpython \
    && ./configure --prefix=/opt/python3.15 --with-ensurepip=no > /dev/null \
    && make -j"$(nproc)" > /dev/null \
    && make install > /dev/null \
    && ln -s /opt/python3.15/bin/python3.15 /usr/local/bin/python3.15 \
    && cd / && rm -rf /tmp/cpython /tmp/Python-3.15.3.tar.xz \
    && python3.15 -c "import sys; assert sys.version_info[:3] == (3, 15, 3), sys.version"

# brython-run PROGRAM.py runs a Python program with Brython under Node.js,
# loading the source files of the checkout in /app (www/src/*.js in the order
# of scripts/core_scripts.py, then www/src/brython_stdlib.js), so a change in
# www/src takes effect without rebuilding brython.js. It only provides the
# browser globals Brython reads at load time and sends sys.stdout/sys.stderr
# to the process's stdout/stderr; the exit status is 1 when the program raises.
COPY --chmod=755 <<'EOF' /usr/local/bin/brython-run
#!/usr/bin/env -S node --no-warnings
// Run a Python file with Brython under Node.js, using the source files of the
// checkout (www/src/*.js in the order of scripts/core_scripts.py, then the
// generated www/src/brython_stdlib.js), so changes to www/src take effect
// without rebuilding brython.js.
//
//   brython-run [--root DIR] program.py
//
// DIR defaults to $BRYTHON_ROOT, then /app. Output of print() goes to stdout,
// tracebacks to stderr; the exit status is 1 if the program raised.
'use strict'
const fs = require('fs'), path = require('path'), vm = require('vm')

let args = process.argv.slice(2), root = process.env.BRYTHON_ROOT || '/app'
if (args[0] == '--root') {
    root = args[1]
    args = args.slice(2)
}
if (args.length != 1) {
    console.error('usage: brython-run [--root DIR] program.py')
    process.exit(2)
}
const program = path.resolve(args[0])

// sys.stdout and sys.stderr write what they hold, newlines included, with
// console.log and console.error: send that text as it is
const util = require('util')
let last_char = {}
for (const [method, stream] of [['log', process.stdout], ['error', process.stderr]]) {
    console[method] = (...a) => {
        const text = a.length == 1 && typeof a[0] == 'string' ? a[0]
            : util.format(...a) + '\n'
        if (text) {
            last_char[method] = text[text.length - 1]
            stream.write(text)
        }
    }
}

// What the browser would provide
globalThis.name = ''
globalThis.module = {exports: {}}   // py2js.js exports __BRYTHON__ for bundlers
globalThis.self = globalThis.window = globalThis
globalThis.addEventListener = () => {}
globalThis.MutationObserver = class { observe() {} disconnect() {} }
globalThis.location = {href: 'file://' + program, origin: '', pathname: program}
globalThis.document = {
    getElementsByTagName: () => [],
    querySelectorAll: () => [],
    currentScript: {src: 'file://' + path.join(root, 'www/src/brython.js')},
    addEventListener() {},
    createElement: () => ({}),
    readyState: 'complete',
    dispatchEvent() {}
}

const core = fs.readFileSync(path.join(root, 'scripts/core_scripts.py'), 'utf8')
const names = [...core.split('compiler_scripts')[0].matchAll(/'([a-z_0-9]+)'/g)]
    .map(m => m[1])
for (const name of names) {
    const file = path.join(root, 'www/src', name + '.js')
    vm.runInThisContext(fs.readFileSync(file, 'utf8'), {filename: file})
}
const stdlib = path.join(root, 'www/src/brython_stdlib.js')
vm.runInThisContext(fs.readFileSync(stdlib, 'utf8'), {filename: stdlib})

const $B = __BRYTHON__
try {
    $B.runPythonSource(fs.readFileSync(program, 'utf8'), '__main__')
} catch (err) {
    // Brython has already printed the traceback of a Python exception
    if (err === null || typeof err != 'object' || err.ob_type === undefined) {
        console.error(err)
    }
    process.exitCode = 1
}
// write what is left in the buffers of sys.stdout and sys.stderr
for (const stream of [$B.get_stdout(), $B.get_stderr()]) {
    try {
        $B.$call($B.$getattr(stream, 'flush'))
    } catch (err) {
        // a replaced stream without flush()
    }
}
// a traceback ends with a newline, as in CPython
if (process.exitCode == 1 && last_char.error !== undefined && last_char.error != '\n') {
    process.stderr.write('\n')
}
EOF
RUN printf 'print(6 * 7)\n' > /tmp/smoke.py \
    && test "$(brython-run /tmp/smoke.py)" = 42 && rm /tmp/smoke.py

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app

CMD ["/bin/bash"]
