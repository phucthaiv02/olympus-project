# Task: Support -trimpath in llgo build, run and test (xgo-dev/llgo)

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go)
- Commit: 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (2026-12-09)
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: 1/50 all (our accepted llgo task `recovered/llgo-link-type`), 1/12 mine, checked 2026-12-10
- Title: Support -trimpath in llgo build, run and test
- Language: go — Category: feature_request

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`); raw gtx output in `desc-vi/description.gtx-raw.md`. 316 words (+9 title).

Hand fixes to the gtx output (meaning/grammar only):
- first paragraph: "Please support `-trimpath` flag ... Flags have the same effect ... The `-trimpath=false` is like without the flag." → "Add support for the `-trimpath` flag to ... The flag has the same effect when it is set through `GOFLAGS`, and `-trimpath=false` behaves as if the flag were absent."
- "`@` mark, version" → "an `@`, the version"; "This recording" → "This spelling"; "These are `runtime.Caller`" → "That covers `runtime.Caller`"; "returns empty string" → "returns an empty string"; "cannot reuse" → "must not reuse"; "is located in `reflect/value.go`" → "is reported in `reflect/value.go`".

## Duplicate checks (2026-12-10)

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | not implemented | `cmd/internal/flags/native.go:81` "LLGo does not implement artifact path trimming"; `internal/goflags/native.go:42` rejects `-trimpath`; `cmd/llgo/native_cmd_test.go:135` asserts the rejection |
| 2 | PRs/issues `trimpath` (xgo-dev/llgo) | only unrelated | `gh pr/issue list --state all --search trimpath`: #3050 OPEN "cl: support file and line compiler variables" (FILE/LINE compiler variables, says -trimpath stays unsupported; different feature), #2938 OPEN proposal C predefined macros `__FILE__`/`__LINE__` (different), #2174 CLOSED bounded parallel compilation (mention only), #2649 CLOSED Go command-line compatibility proposal (lists "Implement `-trimpath` and `-buildvcs`" as a planned item, so the feature is aligned, not declined), #2480/#1239/#2325 unrelated |
| 3 | `reproducible`, `prefix-map`, `path trimming` | nothing on trimming | hits are #2422 (Windows reproducible toolchains), #3272 (ThinLTO cache), #3093 (linker options) etc.; none rewrites source paths |
| 4 | goplus/llgo (old name) | none | same searches return nothing |
| 5 | design decisions | none against | #2649 table: "`-trimpath` Loader-only ... LLGo debug and artifact paths are not rewritten under the complete Go contract"; roadmap row "Implement `-trimpath` and `-buildvcs`" |
| 6 | this project | none | only `recovered/llgo-link-type` uses this repo (different feature: `//llgo:link` on types) |

## Layers to change

1. Flags: `cmd/internal/flags/gobuild.go`, `native.go`, `cmd/internal/compat/manifest.go`, `internal/goflags/native.go`, `gobuild.go` (accept the flag, also from `GOFLAGS`, parse its boolean value into the build config).
2. Build driver: `internal/build/build.go` (config field, rewrite rules from the loaded packages and their modules, `runtime.defaultGOROOT` empty), `collect.go`/`fingerprint.go` (cache identity), new `trimpath.go`.
3. SSA program: `ssa/package.go` (rewrite on the program, copied to backend programs used by parallel workers), `ssa/di.go` (DWARF file names).
4. Compiler: `cl/compile.go`, `cl/instr.go` (funcinfo, pcline records, caller-location and panic-location strings).

## Behaviours the tests cover (one per line)

- `llgo build -trimpath`: `runtime.Caller` in main module (`example.com/trimapp/main.go:N`) and nested package
- versioned dependency from a module proxy: root package and subpackage as `example.com/trimdep@v1.2.0/...`
- directory-replaced module (`replace => ./third_party/trimrep`): `example.com/trimrep/nested/rep.go`
- `FuncForPC(...).FileLine` for main-module, dependency, std (`strings/strings.go`) and LLGo replacement std (`reflect/value.go`) functions
- `runtime.Callers` + `CallersFrames` frames
- `runtime.GOROOT()` == ""
- panic traceback (index out of range) names `example.com/trimapp/inner/inner.go:N`, not the module dir
- binary bytes contain no module dir, workspace dir, module cache, `$GOROOT/src`, `$LLGO_ROOT/runtime/`
- DWARF line tables name the trimmed files and no absolute fixture path
- no flag and `-trimpath=false`: absolute path
- cache separation: untrimmed → trimmed → untrimmed → trimmed with one cache directory, each with its own paths
- `llgo run -trimpath`, `GOFLAGS=-trimpath llgo run`, `llgo test -trimpath -v` (positions in `_test.go` and package files)

## Requirement clauses (13)

1 accept `-trimpath` for build/run/test; 2 same via `GOFLAGS`; 3 `-trimpath=false` = absent; 4 main module and dir-replaced modules → import path + file; 5 versioned deps → module@version/subdir/file; 6 std → import path + file; 7 LLGo replacement/patch sources of a std package → that package; 8 line numbers unchanged; 9 same spelling in Caller, Callers/CallersFrames, FuncForPC.FileLine, panic traceback; 10 DWARF line tables use the names; 11 `runtime.GOROOT()` empty; 12 binary has no absolute path of project, module cache, GOROOT sources, LLGo runtime sources; 13 shared cache, no reuse across modes, each build has its own mode's paths.

## Risks

- Very active repo (several merges a day): a nearby PR could land `-trimpath` before submission; re-run the dup check right before submit.
- #3050 (FILE/LINE compiler variables) and #2938 are open and touch position strings; not implemented here.
- Difficulty: the reference solution is small (about 140 lines of non-test code, 13 files). The hard part is finding every place positions leave the compiler (backend programs of parallel workers, source patches injected through `//line`, replacement packages), which is discovery work; an agent may still finish fast. Local rollout must decide.
- Test run time: the `new` mode builds the fixture about 12 times with llgo (cold std + runtime build for each mode), about 8-9 minutes in Docker.
- The traceback check relies on LLGo printing `file:line` for a runtime panic in a non-runtime package (it does at this commit).

## Platform
- Challenge ID: kh73rh7y5rr504nf24pna99vgh8kspvq
- URL: https://shipd.ai/quests/olympus/challenges/kh73rh7y5rr504nf24pna99vgh8kspvq
- Version (create 2026-12-10): kd721t0634sm47mm4mc6kygphs8kr277
