# Task: Keep partial data and report client paths for errors from boundary lookups (movio/bramble)

- Repo: https://github.com/movio/bramble (MIT, Go, 513 stars, last commit on `main` 2026-11-23 — `repo_check.sh` OK, `work/dup/repo_check.txt`)
- Commit: 9d65ab408436f0c99fa86fcfbae9b1beb337e90a (same as `bramble-defer/`)
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all 4/50, mine 0/12, checked 2026-12-09 (`slots.sh usable`, re-read 2026-12-10); `slots.sh need movio/bramble` printed nothing on 2026-12-10.
- Title: Keep partial data and report client paths for errors from boundary lookups
- Language: go — Category: bugfix
- Status: PILOT (Mode A, round 1). Only description, task.json, Dockerfile written; no test/solution until the local pilot rollout reaches ≥ 250K.

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy `desc-vi/description.vi.md`); raw gtx output `desc-vi/description.gtx-raw.md`. 330 words (+12 title).

Manual fixes over gtx (meaning errors only):
1. "Fix gateway when" → "Fix the gateway when" (article).
2. "For objects in the error response," → "For objects in a response that contains errors," (gtx made it sound like an error-only response).
3. "This is true for the service's response to the query's root field, and for each boundary query's response." → "...for the response of the service that returns the query's root field, and for the response of each boundary query." (gtx attached "root field" to the wrong noun).
4. "and indexes of the list from the root to the object, then to the path of the service inside the object." → "and list indexes from the root to the object, followed by the service's own path inside the object." (garbled order).

Earlier gtx passes also produced "`name` of `Person` paid by A" and "Objects appear in as many positions as there are errors" (reversed); fixed in the Vietnamese source, not by hand.

See `description.md`.

## Claims of the research brief, verified in code (read only)

| Claim | Verdict | Evidence |
|---|---|---|
| client turns any `errors` into a Go error even with `data` | true, but data is NOT lost there: `Response{Data: out}` decodes into the caller's pointer before the error is returned | client.go:190, 203 |
| executeRootStep / executeChildStep return before scheduling `step.Then` after any error | true | execution.go:127-129 (root), 186-188 (child) |
| non-array lookups return `nil, err`, dropping all batches | true: the first failing batch returns `nil, err`; earlier batches' data and the failing batch's own `data` are dropped, later batches never sent | execution.go:238-241 |
| array lookups keep data | true: `return data.Result, err` | execution.go:264 |
| `Path: ge.Path` is the downstream path | true (PR #177 / 22dd850); for boundary steps it is `["_result", i, ...]` or `["_N", ...]` | execution.go:305, 495, 505 |
| ids deduped through a map (random order) | true | execution.go:421-428 |
| non-array output order is random too | true (extra finding): `for _, value := range partialData` iterates a map | execution.go:242 |
| bubbleUp adds "got a null response" for a path that already has an error | true, and it is an **existing convention pinned by `TestQueryError`** (execution_test.go:153-172 expects both errors) and accepted in issue #262. Removing it would change an existing test → dropped from scope; tests use nullable fields for the erroring field | execution_test.go:153-172 |
| (extra) bubbleUp stops checking the remaining fields of an object after the first null field (`return` inside the field loop) | true; out of scope, test fixtures must not depend on it | execution_result.go:212-221 |

Local probe: `work/zz_probe_test.go` (not run: Windows Application Control blocks the compiled test binary in %TEMP% and in the project folder; Docker not allowed in this stage). The verdicts above come from reading the code.

## Duplicate checks (2026-12-10)

Keywords: partial, partial data, partial response, error path, errors path, boundary error, nested boundary, downstream error, null bubbling, `_result`; identifiers `ge.Path`, `selectionPath`, `extractAndDedupeBoundaryIDs`, `partialData`, `step.Then`, `PathIndex`, `createGQLErrors`. Raw outputs in `work/dup/`.

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | not implemented | `code_check.sh` (`work/dup/code_check.txt`): `_result`/`_N` paths are only produced (execution.go:495, 505), never mapped back; no code translates error paths; children skipped after errors (execution.go:127, 186). Only path logic with list indices is `bubbleUpNullValuesInPlaceRec`/`appendPathIndex` (execution_result.go) for gateway-generated errors |
| 2 | removed on purpose | no | `ge.Path` added by 22dd850 (PR #177) to stop overriding the downstream path with the insertion point; nothing translating paths was ever added or removed. `.github/design.instructions.md` (only on branch `copilot/analyse-bramble-repo`, f6c6201) describes merging/bubbling, no statement against partial errors |
| 3 | PRs by keyword | none doing this | `dup_search.sh` (`work/dup/dup_search.txt`): only #177 (merged, path passthrough — the predecessor), #74 (pipeline rewrite), #324 (design doc, open), #217/#169 (unrelated) |
| 4 | code of other PRs | none | `pr_code_check.sh --grep 'ge\.Path|Path:|_result|extractAndDedupeBoundaryIDs|partialData|step\.Then|PathIndex|createGQLErrors' execution.go execution_result.go executable_schema.go client.go` (`work/dup/pr_code_check.txt`): ~60 overlapping PRs, hits are only the lines that created the current code (#167, #174, #166, #159, #177, #246); no PR maps subquery paths or schedules children after errors. Open PRs touching these files: #217 (nodes query), unrelated |
| 5 | similar issues | none | all 80 issues listed (`work/dup/issues_all.json`, `issues_filtered.txt`); `issue_check.sh show` on #97, #262, #191, #83 (`work/dup/issue97.txt`, `issues_show.txt`): #97 open RFC "require boundary accessors to return a nullable result" (contributors agree: root accessors nullable — consistent with this task); #83 open "use `[Foo]!` so one error doesn't null-out the whole array" (same direction); #262 closed not_planned (multipart upload, shows the duplicate null error as accepted output); #191 not_planned (fragment issue, unrelated) |
| 6 | design decisions | none against | no Discussions hit; docs/sharing-types.md:58-63, 95-97 recommend nullable accessors and null padding so missing records don't take down the rest; PR #177 maintainer (pkqk) asked whether the point was "the path in the subquery, instead of the original query" — the original-query path is the stated goal |
| 7 | ecosystem / forks | none copyable | `gh api "repos/movio/bramble/forks?sort=newest&per_page=30"` (55 forks, `work/dup/forks.txt`); every fork pushed after creation compared to `movio:main` (`work/dup/forks_compare.txt`): ahead commits only in dkuryakin (`@common`, enums), cheku-bhutan (cors), SundaeSwap (subscriptions, intrinsic API, utility types; its execution.go diff has no path/children change), karatekaneen (nodes query), ichaly (compose), labala-sravani (compression). `gh search code '"selectionPath"'` / `'"_bramble_id" "PathIndex"'`: only movio/bramble itself. Apollo Gateway / graphql-go-tools rewrite subgraph error paths but with a different architecture (JS / Go resolve planner) — not copyable line by line |
| 8 | this project | no overlap | `grep -ril movio/bramble */TASK.md */*/TASK.md`: only `bramble-defer` (@defer, different behaviour). `bramble-serial-mutations/` (pilot in parallel) is about running mutation root fields one after another in `Execute`; this task does not change root-step ordering (disjoint behaviour; both touch execution.go) |

## Layers to change (real paths, read)

1. **Boundary lookup batching** — `execution.go` `executeBoundaryQuery` (227-265): single-id accessors must keep every batch's `data` and collect every batch's errors instead of returning `nil, err`; keep the alias→id relation (`_N` is global across batches, built in `buildBoundaryQueryDocuments` 485-512).
2. **Execution scheduling** — `execution.go` `executeRootStep` (100-146) and `executeChildStep` (161-212): schedule `step.Then` from the partial data even when an error came back (root and boundary steps); errgroup/maxRequest unchanged.
3. **Error model** — `execution.go` `createGQLErrors` (267-342), `executionResult` (19-24), `extractAndDedupeBoundaryIDs` (416-431): keep for each boundary error the looked-up id + type (from the ordered id list used to build the document, not from the map-ordered output) and the path suffix after `_result,i` / `_N`; root-step errors keep `ge.Path`.
4. **Post-merge path translation** — `executable_schema.go` `ExecuteQuery` (251-305) + `execution_result.go`: after `mergeExecutionResults` and **before** `bubbleUpNullValuesInPlace` (which nulls parents in place), walk the merged tree along the step's full insertion point (nested steps carry the full insertion point, the executor only trims it for id extraction — `trimInsertionPointForNestedBoundaryStep` 362-378), through list indices and aliases, match `_bramble_id`/`_bramble__typename`, and emit one error per matching position.

No layer has a template to copy: the only existing path builder (`bubbleUpNullValuesInPlaceRec`) walks a selection set, not an insertion point + id match.

## Gates

| # | Verdict | Evidence |
|---|---|---|
| G1 template nearby | PASS | no code maps subquery paths; bubbleUp path builder is a different walk (selection set, not id match) — execution_result.go:192-300 |
| G2 port from reference impl | RISK (low) | Apollo Gateway / graphql-go-tools rewrite subgraph error paths, but different planner/merge; not portable line by line |
| G3 fork/PR doing it | PASS | check 3, 4, 7 above; 0 forks with related commits |
| G4 all_used > 0 | RISK | 4/50; the hidden submissions were all `@defer` (bramble-defer prechecks Plagiarism Review); this idea touches different behaviour |
| G5 obvious gap / official suite | PASS (low risk) | no spec test suite for federation error paths; the gap is visible only with partial responses |
| G6 ≥3 layers | PASS | 4 layers above (batching, scheduling, error model, post-merge translation), each required for the example |
| G7 behaviour scope | PASS | one rule group (partial responses: keep data, continue lookups, client paths); 12 clauses, 330 words |
| G8 famous / full repo | PASS | 513 stars, 4/50 |
| G9 library does the heavy part | PASS | gqlgen/gqlparser only provide `ast.Path`; merging and lookups are bramble's own |
| G10 first attempt wrong | RISK (medium) | naive fix = prefix the insertion point to `ge.Path` (or map `_result` index to the output index) and remove the early `return`. Runtime-only failures: (a) ids are deduped through a map and single-id output is built by map iteration → index→id mapping is right only sometimes (flaky, seen only by running repeatedly); (b) list indices of the client response are missing (insertion point has no indices) → wrong path for lists; (c) duplicated object gets one error instead of one per position; (d) a looked-up object returned as `null` has no `_bramble_id` in the data → mapping via data fails for exactly the case the error points at; (e) nested hops: executor only has the trimmed insertion point → path loses the parent's indices; (f) translating after `bubbleUpNullValuesInPlace` loses objects that bubbling nulled; (g) single-id accessors still drop data unless batching is rewritten. (a), (d), (f) are not visible from reading alone. Counter-risk: Go test cycle is seconds, agent can see most of (b), (c), (e) from the example in the description |
| G11 one-way feature? | RISK (medium) | changes how executor and merge coordinate (id order recorded during execution, consumed after merge, before bubbling) — not a single branch; but no expensive build loop like llgo |
| G12 prechecks seq-length prediction | n/a | not pushed (pilot) |

## Behaviours the tests should cover (one per line)

- list accessor: B errors on `rating` of id 2 present twice → two errors `["movies",1,"rating"]`, `["movies",3,"rating"]`, message unchanged; all other fields present
- B answers ids in the order requested (fixture parses ids from the document), errors index into that order
- single-id accessor (`movie(id:)`): same expected data and paths; every movie's B fields present
- single-id accessor with > 50 ids (two batches), error in the first batch: fields of both batches present, errors from both batches translated
- follow-up lookups still run after a partial answer from a boundary query: authors' `name` present
- follow-up lookups still run after a partial answer from the root service; root error path unchanged (e.g. `["movies",2,"title"]`)
- error from a nested lookup (`people` on A, `name` of `p2`) → `["movies",1,"reviews",0,"author","name"]` and `["movies",3,...]`
- lookup returns `null` for id 2 with error path at the object → `["movies",1]`, `["movies",3]`
- aliases: `{ films: movies { t: title score: rating } }` → `["films",1,"score"]`
- boundary object under a non-list field (`movie(id:)` root) → path without index (`["movie","rating"]`)
- errors compared as an unordered set; repeat with `-count` to catch order-dependent mapping
- regression: existing suite (incl. `TestQueryError`, timeout test) passes unchanged

## Requirement clauses (12)

1 keep every field a service returned when it sends `data` + `errors`; 2 for list and single-id boundary queries; 3 continue fetching other services' fields for objects in a partial response; 4 for the root-field service's response; 5 for every boundary query's response; 6 error keeps the service's message; 7 error inside a looked-up object reported at the object's position in the client response; 8 path = response keys (aliases) + list indexes, then the service's own path inside the object; 9 null object with error at the object → path stops at the object; 10 one error per position of a duplicated object; 11 applies to nested boundary queries; 12 order of errors not significant.

## Risks

- Run length (main risk): same repo as bramble-defer (170K); Go build/test loop is seconds, not minutes; several G10 traps are visible from the description's example. Honest estimate 150K–300K; the pilot rollout decides (< 250K → Mode A).
- Nondeterminism: correct solutions must not depend on map order; hidden tests must compare errors as sets and be run with `-count` ≥ 5 to be stable.
- Root-step errors on non-null fields keep producing the extra "got a null response" error (existing convention, `TestQueryError`); tests avoid asserting exact error counts in non-null cases.
- Out of scope / unspecified (not to be tested): errors without a path, non-GraphQL errors (timeouts, HTTP status) — they keep the insertion-point path; the bubbleUp early `return` (execution_result.go:221); abstract boundary types; mutation ordering (bramble-serial-mutations).
- Textual overlap with bramble-serial-mutations in `executeRootStep`/`Execute` if both tasks proceed (different behaviour, separate tasks).
- Description is at 330 words; any added clause must replace one.
