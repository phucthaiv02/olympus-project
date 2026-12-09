# Task: Report source positions and call chains for runtime errors (benhoyt/goawk)

- Repo: https://github.com/benhoyt/goawk (MIT, Go)
- Commit: 89ed3c858bc7a06e77429698f6546f53a2dceecb (2026-12-08)
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: 0/50 all, 0/12 mine, checked 2026-12-09
- Title: Report source positions and call chains for runtime errors
- Language: go — Category: feature_request
- Challenge ID: (not pushed)

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`). Raw gtx output: `desc-vi/description.gtx-raw.md`. 344 words (+9 title).

Hand fixes to the gtx output (meaning errors only): "Tell the GoAWK runtime error" → "Make GoAWK runtime errors tell"; "Rows and columns" → "Lines and columns"; "Location is the location" → "The position is that"; "the entire first part of the `for` loop" → "the whole header of a `for` loop"; "this style has" → "the type gets"; "`Position` is an `lexer.Position`, and equals zero" → "is a `lexer.Position`, and is the zero value"; "innermost call at the top" → "innermost call first"; "at the call" → "at the call site"; "the error has a location printed in the form" → "an error with a position is printed as"; "Then comes an `name called from ...` line" → "It is followed by one line ..."; "the name of the file it contains and the number of lines in that file" → "names the file it is in and the line number within that file"; "occurring at the time" → "active at the time"; "sequence" → "chain"; "location" → "position" throughout.

See `description.md`.

## Duplicate checks

Keywords: line number, runtime error, error position, stack trace, traceback, `called from`; code touched: `interp.Error`, `newError`, `execute`, `CallUser`, `compiler.Compile`, `ast.Action`, goawk.go `errorExit`.

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `interp.Error` is `{message string}` only (interp/interp.go:51); `goawk 'BEGIN{print 1/0}'` prints `division by zero`; `TestCommandLine` pins that bare text (goawk_test.go:410); `ast.Action` has no position; compiler keeps no offset→position data |
| 2 | removed on purpose | no | no commit adds/removes runtime error positions (history of interp/interp.go `type Error`) |
| 3 | PRs/issues by keyword | none relevant | `gh search issues "line number"/"runtime error"/"error position"/"stack trace" -R benhoyt/goawk --include-prs` (2026-12-10): only #150/#151/#153 (FileReader: file names for parse errors and coverage), #144 (coverage), #148/#175 (resolver refactors), #17 (panic in native function config), #3, #206 — none about runtime error positions |
| 4 | code of other PRs | none | all 300 PRs scanned (by the orchestrator, 2026-12-09): none touches `interp.Error` to add positions/frames |
| 5 | maintainer declined | no | Ben Hoyt declines gawk-only extensions; this is not a language extension (no AWK syntax or semantics change), only error reporting |
| 6 | forks | none copyable | no fork with runtime error positions found |
| 7 | this project | none | no other task folder on goawk |

## Layers to change

1. Parser / AST (`parser/parser.go`, `internal/ast/ast.go`): `Action` needs the start position of its pattern; statements already have `Start`.
2. Compiler (`internal/compiler/compiler.go`): per code block (BEGIN/END are concatenated, patterns, bodies, functions) a table from bytecode offset to statement/pattern start, with nested statements restoring the outer position, the `for` header and loop conditions (compiled after the body) mapped to the loop statement; call-site positions for `CallUser`.
3. VM (`interp/vm.go`): find the offset of the failing instruction without per-instruction cost (52 `return err` sites, for-in executes a sub-range of the parent block), leave control-flow signals (`returnValue`, next, exit, break) untouched, add a frame while unwinding through `CallUser`, wrap native function errors.
4. Public API (`interp/interp.go`): `Error.Position`, `Error.Frames`, `Frame{Function, Position}`, `Unwrap`.
5. CLI (`goawk.go`): `file:line:col: msg` + `name called from file:line:col` lines, line mapping across `-f` files via `parseutil.FileReader.FileLine`; update the existing `TestCommandLine` expectation for `BEGIN { print 1/0 }`.

## Behaviours the tests cover (one per line)

- error in a function: position of the failing statement, one frame with callee name and call position (example from the description)
- nested calls over several lines: frames innermost first
- error in the second statement on a line, augmented assignment, tab-indented line, multi-byte UTF-8 before the statement (column in bytes)
- `if` condition, `else` branch, `while` condition (evaluated before and after the body), `while` body, `do`-`while` condition, `for` init / condition / post (all at `for`), `for` body, `for`-`in` body, nested bare blocks
- field assignment, field increment, `NF` assignment, `FS` assignment with an invalid regex, dynamic regex in `sub`, `printf` and `sprintf` format errors
- error on a later record, in END, in the second BEGIN block and second END block (concatenated blocks)
- error in a pattern, in the end half of a range pattern (pattern start), in a function called from a pattern / from an action / from a for-in loop / with an array parameter, a for-in loop inside a function (exactly one frame), recursion
- I/O: `NoFileWrites` print redirect, `NoFileReads` getline in a while condition, `NoExec` pipe and `system()`
- call depth limit: position of the failing call statement, one frame per active call (count equals the depth in the message), last frame at the BEGIN call site
- native function errors: `errors.Is` sentinel, `errors.As` custom type through `%w`, error inside a user function (frame), same `Error()` text
- no position: missing input file (still `errors.Is(fs.ErrNotExist)`), invalid `FS=...` operand, invalid `Config.Vars`
- control flow (`next`, `exit` in a function, `return` from inside for-in) unaffected
- repeated `Interpreter.Execute`: same position and frames each run (frames don't accumulate)
- CLI: an invalid `FS` printed with a position when assigned in a statement and as a plain line when assigned by a `FS=...` operand; exact stderr for the example, a no-function error, nested frames over stdin input, a pattern error, `-f -` program (`<stdin>`), three `-f` files (lines mapped per file, frames in other files, `-f -` mixed with files), exit status 1

## Requirement clauses (15)

1 record start line/column of the executing statement or pattern; 2 record the chain of user-function calls; 3 1-based, columns in bytes; 4 all runtime errors incl. I/O, native, call depth; 5 innermost statement; 6 `if`/`while`/`do` conditions belong to the statement; 7 whole `for` header belongs to the `for`; 8 range pattern halves use the pattern start; 9 errors outside statements/patterns have no position; 10 `Error()` text unchanged; 11 `Position lexer.Position`, zero when none; 12 `Frames []interp.Frame` innermost first, `Frame{Function, Position}` (call-site name position); 13 native errors as `*interp.Error`, reachable by `errors.Is`/`As`; 14 CLI `file:line:col: message` + `name called from file:line:col` per frame; 15 `-f` files: file name and file-relative line.

## Risks

- Run length: the reference solution is small (about 250 added lines, 7 files; 56 of the vm.go changes are the mechanical `return err` → `return ip, err`). The design space is narrow once the solver finds `Stmt.StartPos()` and the existing `FileReader.FileLine`; a strong agent may finish well under 256K/500K. Local rollout must decide before spending platform tokens.
- Platform similarity: goawk is a popular benchmark repo with many recent benchmark-style forks; other platform tasks on goawk may exist (slot count was 0/50 on 2026-12-09, so none on this platform). Plagiarism Review / Scope Gate must confirm.
- The solution changes one existing test expectation (`TestCommandLine`, `BEGIN { print 1/0 }` now prints `<cmdline>:1:9: division by zero`), so solution.patch touches `goawk_test.go`; an agent must do the same or base fails. Local prechecks may WARN.
- Regex error texts include Go's regexp wording (with internal flags); tests only check the `invalid regex "..."` prefix there.
- The call-depth test relies on the depth printed in the message (1000), not on a constant.
- Not specified and not tested: errors in the implicit `{ print $0 }` of a pattern without action, errors when closing files at exit, coverage mode (`-covermode`), context cancellation errors.

## Platform
- Challenge ID: kh7bhj8ssft2hqmb9p0mkc8yfx8kshny
- URL: https://shipd.ai/quests/olympus/challenges/kh7bhj8ssft2hqmb9p0mkc8yfx8kshny
- Version (create 2026-12-10): kd721eyaacg76she7wfvvsm4hn8ks9x9
