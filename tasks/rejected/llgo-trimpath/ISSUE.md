# llgo: support `-trimpath` in build, run and test

(Local issue, written for this task; not posted to GitHub.)

`go build -trimpath` is the standard way to get binaries that do not leak the
build machine's directory layout and that are reproducible across checkouts.
`llgo build -trimpath`, `llgo run -trimpath` and `llgo test -trimpath` are
rejected today ("LLGo does not implement artifact path trimming"), and so is
`GOFLAGS=-trimpath`, so projects that set it in CI cannot build with LLGo at all.

The Go command line compatibility proposal (#2649) lists "Implement `-trimpath`
and `-buildvcs`" as a planned item for build-producing commands. This issue asks
for the `-trimpath` half.

## Expected behaviour

With `-trimpath` (command line or `GOFLAGS`), every source position the program
can observe uses Go's trimmed spelling:

- main module and directory-replaced modules: `<import path>/<file>`, e.g.
  `example.com/app/inner/inner.go`;
- dependencies selected by version: `<module>@<version>/<subdir>/<file>`, e.g.
  `example.com/dep@v1.2.0/sub/sub.go`;
- standard library: `<import path>/<file>`, e.g. `strings/strings.go`; LLGo's own
  sources for a standard package are reported under that package too
  (`sync/atomic/<file>.go`).

This applies to `runtime.Caller`, `runtime.Callers`/`CallersFrames`,
`runtime.FuncForPC(...).FileLine`, panic tracebacks and the DWARF line tables.
`runtime.GOROOT()` returns `""`. The executable contains no absolute path of
the workspace, the module cache or GOROOT's sources. Trimmed and untrimmed
builds share the cache directory but never reuse each other's compiled
objects. `-trimpath=false` behaves like no flag.

## Layers

flags (`cmd/internal/flags`, `internal/goflags`, compat manifest) → build
config and cache identity (`internal/build`) → runtime position metadata in the
compiler (`cl`: funcinfo, pcline and caller-location records) → DWARF file
names (`ssa/di.go`) → `runtime.defaultGOROOT`.

## Not in scope

The `__FILE__`/`__LINE__` compiler variables of #2938/#3050, `-buildvcs`, and
path rewriting inside C objects compiled from cgo or runtime C sources.
