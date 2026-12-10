# Task: grep: rewrite nested matches inside-out instead of discarding them (odvcencio/gotreesitter)

- Repo: https://github.com/odvcencio/gotreesitter (MIT, Go, 601 stars, 60 forks, not archived, last push 2026-12-10)
- Commit: 8d556150eec629211e11bcb5cea5c63a74d701d1 (2026-12-09, "fix(make): recognize export as a rule target (#1981)")
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all_used 5/50, mine 0/12, checked 2026-12-09 (`slots.sh usable`: `odvcencio/gotreesitter,2026-12-09,yes,MIT,5,50,0,12`; `slots.sh need` prints nothing, so still fresh)
- Title: grep: rewrite nested matches inside-out instead of discarding them
- Language: go — Category: feature_request
- Test output: junit_xml
- Status: PILOT (stage 1 only). No `test.patch` / `solution.patch` yet: rollout thử (local-rollout) decides first.

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`); gtx output kept in `desc-vi/description.gtx-raw.md` (that raw file is from the translation run before the sentence "Mỗi match được viết lại đúng một lần." was removed). 250 words (+9 title), 14 requirement clauses.

Manual fixes to the gtx output (meaning errors only):
- "When nested in three or four levels, the results should be the same" → "With three or four levels of nesting, the result must be right in the same way" (gtx said "the same" as if the output did not change).
- "cannot be searched for matches again" → "is not searched for matches again" (rule, not ability).
- "each outermost match has been rewritten to correspond to exactly one edit" → "each outermost rewritten match has exactly one edit".
- "The new parse error checking is done" → "The check for new parse errors is done".
- "The `RunQuery` and `replace { ... }` do the same" → "`RunQuery` with `replace { ... }` does the same" (gtx turned "with" into "and").
- "is considered based on the original code" → "is checked against the original code".
- "the code X is changed to Y" → "the code X becomes Y"; "`gotreesitter grep -r` instruction is also rewritten" → "command also rewrites" (gtx made the command the object).
- "receives the `$E` code" → "receives the code of `$E`"; "within" → "inside".

See `description.md`.

## What the code does today (verified at the pin, Go 1.23.4 in WSL, probe test deleted afterwards)

- `grep/rewrite.go:160-185` (`Replace`) and `grep/query.go:219-241` (`computeEdits`, used by `RunQuery` when there is a `replace` clause): sort candidates by start, outer first on equal start, keep the first, and drop every later candidate that starts before the last kept end with diagnostic `overlapping match discarded`.
- The match engine does return the nested matches (`grep.Match` on `a.Unwrap().Unwrap()` gives `[25:35]` and `[25:44]`).
- Observed outputs: Rust `$E.unwrap()`→`$E?` on `a.unwrap().unwrap()` = `a.unwrap()?` (+1 discard); Go `$E.Unwrap()`→`must($E)` on `f(a.Unwrap(), b.Unwrap()).Unwrap()` = `must(f(a.Unwrap(), b.Unwrap()))` (+2 discards); depth 3 = `must(a.Unwrap().Unwrap())`; `$E.Twice()`→`pair($E, $E)` = `pair(a.Twice(), a.Twice())`; `$A.Add($B)`→`$A + $B` on `a.Add(b.Add(c)).Add(d)` = `a.Add(b.Add(c)) + (d)`; `find go::$E.Unwrap() where { not matches($E, "^b$") } replace { must($E) }` on `f(b.Unwrap(), c.Unwrap()).Unwrap()` = `must(f(b.Unwrap(), c.Unwrap()))` (+1 discard). `a??` parses in Rust without errors.
- `$$$X` is compiled to a single-node capture (`grep/compile.go:257-270` `placeholderExpr`, `:277-290` `bubbledPlaceholderExpr`, both `(_) @NAME` for `mv.Variadic`): `$FN($$$ARGS)` on `f(a, b)` captures the whole `argument_list`, so `w($FN, $$$ARGS)` gives `w(f, (a, b))` plus a new parse error. The second scenario from the research (`f(g(x))` → `w(f, w(g, x))`) therefore does not work even without nesting; it is left out. Every scenario in the description uses only `$NAME` captures that are not a sole call argument (a sole argument captures `argument_list` with its parentheses: `strings.TrimSpace($X)`→`trim($X)` gives `trim((…))`, existing convention, see `TestReplace_ConsoleLogToInfo`).
- Docs: `grep/doc.go` presents Replace as rewriting matches; `rewrite.go:36` documents the discard ("Overlapping matches are discarded (the earlier match wins)"); no doc, changelog or non-goal says nested rewrites are unsupported on purpose. The only test (`grep/rewrite_test.go:282-309` `TestReplace_OverlapDetection`) asserts nothing and logs "match engine may not return nested matches".

## Duplicate checks (2026-12-10)

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `code_check.sh` "overlapping match", "nested match", "inside-out", "innermost", "computeEdits", "substituteTemplate", "findMatchRoot": only the discard itself (`grep/rewrite.go:36,169,179`, `grep/query.go:226,235`); "innermost" hits are unrelated (scanners, highlighter). `gotreesitter.Rewriter` (`internal/engine/rewrite.go:102-115`) rejects overlapping edits, no composition code anywhere |
| 2 | removed on purpose | no | the discard came with the initial commits `e26c176fd` (rewrite engine) and `e650a8706` (query/where/replace), 2026-03-16; `git log -- grep/` has 15 commits, none about nesting; no revert |
| 3 | PRs by keyword | none | `dup_search.sh` "nested rewrite", "overlapping match", "grep replace", "grep rewrite", "structural grep", "nested match", "metavariable": no PR on nesting (only #1157 `#offset!` and #1393 rust, unrelated); `gh pr list --search "grep in:title"`: #1953 (serve worker, -blob, recursive dir walk), #837 (where-clause quoting) |
| 4 | code of other PRs | none | `pr_code_check.sh --limit 400 --grep "overlapping|computeEdits|substituteTemplate|nested" grep/rewrite.go grep/query.go cmd/gotreesitter/grep.go`: 2 overlapping PRs, #1953 (CLI only) and #1949 (rc.3: `countSourceErrors` returns an error, early parse stop), both merged and in the pin, neither touches the discard |
| 5 | similar issues | none | `gh issue list --search grep` / "replace rewrite": #1961, #1864 (CI), #1938 (licenses), #558 (Swift), #98 (OOM), #454 (field reports, nothing on grep rewrite) |
| 6 | design decision | none | no Discussions hits; README "Source rewriting & recursive structural grep" (recursive = directories, #1953); no non-goal in docs/ or CONTRIBUTING |
| 7 | ecosystem / forks | none copyable | `gh api "repos/odvcencio/gotreesitter/forks?sort=newest&per_page=30"` then `compare main...<fork>:main` for the 16 most recently pushed: 13 are 0 ahead, gosuda 6, bavovna 2, davidwalter0 4 ahead, none touches `grep/` or `cmd/gotreesitter/grep.go`. `gh search code "overlapping match discarded"`: only this repo (+ an unrelated Elixir file). ast-grep: `crates/config/src/transform/rewrite.rs` "skip overlapping edits" (lines 70, 142), i.e. outer-first and non-overlapping like today; recursion only through explicitly named `rewriters` on a metavariable (Rust, different API); nothing to port |
| 8 | this project | different mechanism | `grep -ril "odvcencio/gotreesitter" */TASK.md */*/TASK.md`: only `gotreesitter-injection-ranges/` (internal/engine injection ranges + highlighter, root package; no file in `grep/`); this task touches only `grep/` (match → edit composition) |

## Layers to change (all opened and read)

1. Match set and nesting: `grep/rewrite.go` `Replace` (candidates at :82-158, sort/discard at :160-185). Build a containment forest of match roots instead of discarding; chained calls share the start byte (`a.Unwrap()` and `a.Unwrap().Unwrap()` both start at 25), so start-order is not containment order.
2. Capture text after inner rewrites: `grep/rewrite.go` capture collection (:93-121) and `substituteTemplate` (:264-295). A capture's text must be rebuilt from the original bytes with the rewritten inner matches spliced in at offsets relative to the capture start, for every capture, before the template is filled; a metavariable used twice gets the rewritten text twice; an inner match in code the template drops disappears with it.
3. Edit output and validation: `ReplaceResult.Edits` (one non-overlapping edit per outermost rewritten match, consumed by `ApplyEdits` :210-249, by `cmd/gotreesitter/grep.go:179-192` and `cmd/gotreesitter/serve.go:681-695`), and the new-parse-error check (`rewrite.go:189-203`, `query.go:245-257`) on the final code.
4. `RunQuery` path: `grep/query.go` `executeQuery` (:108-151) filters with `where` before `computeEdits` (:156-260), which has its own copy of the candidate/discard logic and works from `Result` capture byte ranges, not query captures. `where` must be checked on original text per match; a failing match is not rewritten but does not hide the passing matches inside it.

Copy risk: layers 1–2 and 4 are two copies of the same logic; once one path is right the other is a port. No other nested-edit composition exists in the repo (`gotreesitter.Rewriter` rejects overlaps).

## Behaviours the tests should cover (one per line)

- Rust `$E.unwrap()` → `$E?` on `a.unwrap().unwrap()` = `a??`
- Go `$E.Unwrap()` → `must($E)` on `f(a.Unwrap(), b.Unwrap()).Unwrap()` = `must(f(must(a), must(b)))` (two inner matches in one capture)
- depth 3 and 4: `a.Unwrap().Unwrap().Unwrap()` = `must(must(must(a)))`
- metavariable used twice: `$E.Twice()` → `pair($E, $E)` on `a.Twice().Twice()` = `pair(pair(a, a), pair(a, a))`
- two captures each holding inner matches: `$A.Add($B)` → `$A + $B` on `a.Add(b.Add(c)).Add(d)` = `a + (b + (c)) + (d)`
- template output not searched again: `$E.Unwrap()` → `$E.Unwrap().Unwrap()` on `a.Unwrap()` = `a.Unwrap().Unwrap()`; on `a.Unwrap().Unwrap()` = four `.Unwrap()`
- `Edits`: one edit per outermost rewritten match, non-overlapping, `ApplyEdits` gives the final code; sibling top-level nests stay separate edits
- no `Diagnostics` entry for nesting; the new-parse-error diagnostic still fires when the final code has new errors
- `RunQuery` + `replace`: same outputs as `Replace`
- `where { not matches($E, "^b$") }` + `must($E)` on `f(b.Unwrap(), c.Unwrap()).Unwrap()` = `must(f(b.Unwrap(), must(c)))`
- outer failing `where`, inner passing: `x.Unwrap().Unwrap()` with `where { matches($E, "^x$") }` = `must(x).Unwrap()` (one edit inside the untouched outer)
- `gotreesitter grep -r 'must($E)' '$E.Unwrap()' file.go` prints the nested rewrite

## Requirement clauses (14)

1 `grep.Replace` rewrites nested matches inside-out; 2 Rust example `a??`; 3 Go example with two inner matches in one capture; 4 three or four levels; 5 a template's `$E` gets the code of `$E` after inner rewrites; 6 a metavariable used twice gets the rewritten code in both places (example); 7 template output is not searched again (example); 8 one edit per outermost rewritten match; 9 edits do not overlap and `ApplyEdits` gives the final code; 10 no `Diagnostics` entry for nesting; 11 parse-error check on the final code; 12 `RunQuery` with `replace` does the same; 13 `where` checked on the original code of each match; 14 a failing match is not rewritten but its passing inner matches are (example); (+ `gotreesitter grep -r` follows the same rules: consequence of 1, counted with 1).

## Eligibility gates (G1–G12)

| # | Verdict | Evidence |
|---|---|---|
| G1 sibling to copy | PASS | no nested composition anywhere: `gotreesitter.Rewriter` rejects overlapping edits (`internal/engine/rewrite.go:102-115`); highlighter "innermost capture wins" (`internal/engine/highlight.go:529`) resolves spans, not text rewriting. Inside `grep/`, `Replace` and `computeEdits` are copies of each other, so the second path is copyable from the first (see Risks) |
| G2 port from reference | PASS (low risk) | ast-grep `crates/config/src/transform/rewrite.rs` also skips overlapping edits (outer wins); its recursion is via named `rewriters` on a metavariable, Rust, different model. No spec or reference implementation of inside-out composition |
| G3 fork / PR | PASS | 16 most recently pushed forks compared, none touches `grep/`; `gh search code "overlapping match discarded"` only upstream; no PR in any state |
| G4 `all_used` > 0 | RISK | 5/50 (at the limit). Hidden submissions on this repo are unknown; one is our own injection-ranges task (different package) |
| G5 obvious gap | RISK (medium) | the discard is visible in code and the only test logs a note about nested matches; an earlier hidden task may have targeted it. No official test suite to copy |
| G6 architectural scope | RISK | four roles (containment forest, capture text rebuilt with relative offsets + template fill, edit output + validation, `RunQuery`/`where` path), each required, but all inside one package (`grep/rewrite.go`, `grep/query.go`); CLI/serve are consumers only |
| G7 behavioural scope | PASS | one rule group (inside-out composition) plus its interaction with `where`; 14 clauses, 250 words |
| G8 famous / full repo | PASS | 601 stars, Go parser/runtime repo |
| G9 dependency does it | PASS | deps are `golang.org/x/sync`, `gopkg.in/yaml.v3`; the query engine only returns matches |
| G10 first attempt wrong | RISK (high) | likely first attempts and how they fail at runtime: (a) sort by depth, emit inner edits then outer edits → `ApplyEdits` splices overlapping ranges back-to-front, garbled text; (b) apply inner edits to the source, then take outer capture text by original offsets → shifted/truncated text as soon as one capture holds two inner matches or a rewrite changes length; (c) one level of parent/child only → depth 3 keeps `Unwrap()`; (d) keep inner edits as separate edits next to the outer → `pair($E, $E)` gets the rewrite once, and the outer template text overwrites them; (e) "re-run Replace until no change" → never stops for `$E.Unwrap()`→`$E.Unwrap().Unwrap()` and ignores `where`; (f) containment by start/end order → chained calls with equal start bytes treated as siblings; (g) fix only `Replace`, forget `computeEdits` → every `RunQuery` case keeps the old output; (h) build nesting from the unfiltered match set → failing outer swallows passing inner, or a failing inner gets rewritten inside a passing outer. Honest caveat: (a)–(h) are found by the agent's own small examples in one `go test` run each, and a careful agent writes the recursive version first; the build/run loop is cheap (seconds). Expected short run unless rollout shows otherwise |
| G11 one-way feature | RISK | changes how match → edit stages coordinate (ordering, shared state between nested matches, `where` vs nesting), but it is one pipeline in one package |
| G12 platform prediction | n/a | not pushed (pilot) |

## Risks

- Run length (main risk): pure-Go, one package, fast `go test` loop, no runtime-only behaviour of the kind that made llgo int128 long. By the lessons table (pkl-recursive-typealias 78K, gotreesitter-injection-ranges 98K) this is likely < 250K; the pilot rollout must decide before any test/solution work.
- Copy between the two paths: `computeEdits` duplicates `Replace`; an agent may refactor both into one helper in one pass.
- Category: the platform turned injection-ranges into `bugfix` (category_alignment). Here the description asks for new behaviour, but the issue reads like a bug ("dropped with a diagnostic"); prechecks may suggest `bugfix`.
- `matchRoot` quirk: the edit range is the smallest node enclosing the captures (`findMatchRoot`), which can be an `expression_statement` of the same span; tests should compare final text, not edit byte ranges.
- Sole-argument captures include parentheses (`strings.TrimSpace($X)` → `$X` = `(…)`); every example avoids them, but a reviewer may probe them. `$$$` stays single-node (separate idea, out of scope, not mentioned).
- Two `where` forms in tests must use `matches`/`not matches` with quoted regex; `contains` on a failing outer also sees inner text, so examples must be chosen carefully.

## Dockerfile

Same base as `gotreesitter-injection-ranges/Dockerfile`; go.mod at the pin still says `go 1.22.0` with the same two requires. Warm-up targets changed to the packages this task touches: `go build ./...` then `go vet ./grep ./cmd/gotreesitter` (both directories exist at the pin; `go vet` type-checks their test files so the tests compile offline). Verified at the pin with Go 1.23.4 in WSL (`GOTOOLCHAIN=local GOFLAGS=-buildvcs=false`): `go build ./...` OK (7m27s, downloads only yaml.v3 and x/sync), `go vet ./grep ./cmd/gotreesitter` OK (1m36s). The image itself was not built (no Docker in this stage).
