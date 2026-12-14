# Task: Execute mutation fields in document order across services (movio/bramble) — PILOT

- Repo: https://github.com/movio/bramble (MIT, Go, 513 stars, last commit on `main` 2026-11-23 — `repo_check.sh` OK 2026-12-10)
- Commit: 9d65ab408436f0c99fa86fcfbae9b1beb337e90a
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all_used 4/50, mine 0/12, checked 2026-12-09 (`slots.sh usable`: `movio/bramble,2026-12-09,yes,MIT,4,50,0,12`); `slots.sh need movio/bramble` printed nothing on 2026-12-10.
- Title: Execute mutation fields in document order across services
- Language: go — Category: bugfix
- Status: pilot (Mode A, R1). No test/solution yet; next step is the trial local rollout.
- Sibling pilot on the same repo/commit: `bramble-partial-errors/` (partial downstream errors / error paths). Scopes kept disjoint: this task does not change how errors or error paths are reported (`createGQLErrors`, execution.go:267), only *whether and when* later mutations run after an error.

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy `desc-vi/description.vi.md`); gtx raw output `desc-vi/description.gtx-raw.md`, produced with `make_description.py` (run with `python` because `uv` is not installed on this machine; same script). Gate: 253 words (+8 title), no flagged phrase after removing a current-behaviour sentence in round 2 of drafting.

Manual fixes to the gtx output (2):
1. "Mutation located in namespace (`@namespace`) must also be the same." → "Mutations inside a namespace (`@namespace`) must behave the same way." (garbled grammar).
2. "the result should always be" → "the result must always be" (requirement wording, no "should").

> Modify the gateway so that the fields of a mutation run one after another in the exact order written in the query, even if they belong to different services.
>
> For example, service A has `incA: Int!`, service B has `incB: Int!`. Both increment a common counter starting from 0 and return the new value. When sending `mutation { a1: incA b1: incB a2: incA }` through the gateway, the result must always be `a1` equals 1, `b1` equals 2, and `a2` equals 3.
>
> Each field of the mutation is only started when the field before it is completely finished. The previous field is only finished when the gateway has retrieved all data for its result, including data from other services. For example, a mutation returns a boundary object whose fields are located in another service. This rule is still true when two adjacent fields belong to the same service.
>
> If a field of a mutation fails because its service returns an error or cannot be called, the following fields still run in order. Their results are still in the response, along with the error.
>
> Mutations inside a namespace (`@namespace`) must behave the same way. Every mutation field in the query, whether located immediately under `Mutation` or in nested namespaces, runs one after another in the order they appear in the query. For example, with `mutation { ns { a1: incA b1: incB a2: incA } }`, where `incA` and `incB` belong to two different services, the results must be 1, 2 and 3.

## Claims verified in the code (brief said "unverified research")

| Claim | Verified | Evidence |
|---|---|---|
| root fields grouped per service by ranging over `ctx.Services` map | yes | plan.go:297-315 `routeSelectionSet` (parentLocation == "") loops `for _, svc := range ctx.Services` and calls `filterSelectionSetByLoc`, which collects **all** fields of that service (non-adjacent `a1`,`a2` end up in one step); `createSteps` (plan.go:110) then ranges over the resulting map → random step order |
| root steps run in parallel | yes | execution.go:54-78 `Execute`: every non-internal root step is `q.group.Go(executeRootStep)` |
| child boundary steps race with other root steps | yes | execution.go:131-145 children of a root step are launched with `q.group.Go` on the same group; nothing orders them against other root steps |
| error does not abort other root steps today | yes | execution.go:127-129 `executeRootStep` returns nil after a request error (result written with errors) |
| namespaces split per service at the root | yes | plan.go:353-370 `filterSelectionSetByLoc`: namespace fields (no location, `URLFor` errors) recurse and rebuild the namespace wrapper per service; docs/federation.md:84 "`Query`, `Mutation` and `Subscription` are implicit namespace types" |
| existing mutation test covers one service only | yes | execution_test.go:2692 `TestMutationExecution` (one mutation field on service A + boundary child on B); plan_test.go:625 `TestQueryPlanSupportsMutations` and the namespaced mutation plan test (plan_test.go:717-) single service |
| extra (found here) `errgroup.Wait` cancels the shared context | yes | golang.org/x/sync v0.22.0 (go.mod:19) errgroup.go:55-60 `Wait` calls `g.cancel`; `newQueryExecution` (execution.go:40-51) derives `q.ctx` from that group, and every downstream request uses `q.ctx` |
| extra: unbuffered results channel, reader started after the dispatch loop | yes | execution.go:50 `make(chan executionResult)`; execution.go:81-87 reader goroutine starts only after the loop; `writeExecutionResult` (execution.go:148-159) blocks on send |
| merge of several root results from the same service | works today for distinct keys | execution_result.go:15-55 `mergeExecutionResults` + executable_schema.go:663 `mergeMaps` recurse into nested namespace maps; results[0] with nil data replaced by an empty map |

Local probe (a throwaway `_test.go` in the clone) could not run: Windows Application Control blocks every compiled test binary ("An Application Control policy has blocked this file"), and docker is out of scope for this stage. The probe file was removed; the clone is clean. All claims above are from reading code.

## Duplicate checks (2026-12-10)

Keywords: serial, serially, sequential, order, execution order, parallel, mutation(s); identifiers `RootSteps`, `mutationObjectName`, `ast.Mutation`, `Phases`; functions touched `Plan`, `createSteps`, `routeSelectionSet`, `filterSelectionSetByLoc`, `Execute`, `executeRootStep`, `executeChildStep`. Raw outputs in `work/` (`code_check.txt`, `dup_search.txt`, `pr_code_check.txt`, `issues_all.txt`, `forks.txt`).

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `code_check.sh bramble "serial" "serially" "sequential" "RootSteps" "mutationObjectName" "in order" "Phases"`: no serial/sequential code at HEAD; `RootSteps` only the flat list (plan.go:69, execution.go:58); `mutationObjectName` only for routing/id handling. Execution path read end to end (table above): no ordering of mutation fields anywhere |
| 2 | removed on purpose | no | commits adding/removing those keywords are the 2021 pipeline rewrite (d9902cc, PR #74) and planner fixes; the pre-rewrite code (`git grep mutation d9902cc^`) only prefixed the document with `mutation`; no commit about ordering mutations; `git log --all --grep=mutation`: only ae98872 (file uploads) |
| 3 | PRs by keyword | none | `dup_search.sh movio/bramble "mutation" "mutations" "serial" "serially" "sequential" "order" "execution order" "parallel"`: #268 uploads, #246 OTel, #177 error path, #74 rewrite, #102 data race (diff read: `requestCount` mutex only), #235 parallel schema fetch, others unrelated |
| 4 | code of other PRs | none | `pr_code_check.sh movio/bramble --grep 'mutationObjectName\|ast\.Mutation\|[Ss]erial\|[Ss]equential\|Phases\|RootSteps' plan.go execution.go executable_schema.go execution_result.go query_execution.go`: ~300 PRs scanned, 65 overlap; grep hits are only existing `RootSteps` fixtures / `parentType != mutationObjectName` lines (#85, #81, #74, #43, #28, #14, #92, #217); open PRs touching these files (#217 nodes query, #342/#324/#295/#169 per bramble-defer) unrelated |
| 5 | similar issues | none | all 80 issues listed (`work/issues_all.txt`); only #157 (resolvers in the gateway, closed, maintainer points to plugins) and #112 (test logging) match "mutat"; nothing on ordering/serial |
| 6 | design decisions | none against | no Discussions hits for any keyword; docs/federation.md "Restrictions" lists only `schema` and Subscription; no non-goal on mutation ordering |
| 7 | ecosystem / forks | none copyable | `gh api "repos/movio/bramble/forks?sort=newest&per_page=30"` (`work/forks.txt`); the 19 forks pushed after creation were fetched as remotes: 138 fork-only commits, `git log --remotes --not origin/main -G 'mutationObjectName\|ast.Mutation\|serial\|sequential'` on plan/execution files: 0; `--grep mutation\|serial\|order`: only 5315038 (json encoder). `gh search code executeRootStep`: only movio/bramble itself. Public reference concept: Apollo query planner's `Sequence` node for mutations (JS/Rust, different architecture) → G2 |
| 8 | this project | no overlap | `grep -ril movio/bramble */TASK.md */*/TASK.md`: `bramble-defer/TASK.md` (@defer, different feature); `bramble-partial-errors/` has no TASK.md yet (pilot running; scope = error reporting, kept disjoint) |

## Layers to change

1. Planner — plan.go `Plan` / `createSteps` / `routeSelectionSet` / `filterSelectionSetByLoc` (plan.go:82-140, 297-370): for mutations, split the root selection (after expanding root fragments) into ordered segments of fields in document order, including leaf mutation fields inside nested namespaces (rebuilding the namespace wrappers per segment), and never merge non-adjacent fields of one service. Copy risk: none (the only existing grouping is the per-service map, the opposite of what is needed).
2. Plan shape — plan.go:68-71 `QueryPlan{RootSteps}` (+ JSON for the debug `plan` extension): needs an ordered list of phases; existing plan tests (plan_test.go `"RootSteps": [...]`) must keep passing for queries and single-service mutations.
3. Executor — execution.go:40-98 `newQueryExecution` / `Execute`, :100-146 `executeRootStep`, :161-215 `executeChildStep`: run phase k and all its child boundary steps (and their nested hops) to completion before phase k+1; avoid the `errgroup.Wait` context cancellation and the unbuffered-channel deadlock; keep going after a downstream error.
4. Merge — execution_result.go:15-55 `mergeExecutionResults`, executable_schema.go:663 `mergeMaps`: several root results from one service and namespace maps split across phases; first result possibly nil after a failed phase. Probably works as is (honest: this layer may need no change).

## Behaviours the tests should cover (one per line)

- `mutation { a1: incA b1: incB a2: incA }` on two services sharing a counter → 1, 2, 3; downstream side-effect log in order A, B, A (deterministic: values come from the fake services' counter, not timing)
- same with longer alternation and repeats (e.g. `b1 a1 a2 b2 a3`) to defeat map-order luck
- mutation returning a boundary object whose field lives in the other service: the lookup records the counter it sees, must equal the value right after that mutation (before the next mutation of the other service)
- two adjacent mutations of the same service where the first one's result needs a boundary lookup on the other service: the lookup sees the state before the second mutation
- failing mutation (service returns an error / HTTP 500) on a nullable field in the middle: later mutations still run in order, their values are in `data`, the error is in `errors`
- namespaced mutations `mutation { ns { a1: incA b1: incB a2: incA } }` → 1, 2, 3; nested namespaces mixed with root fields
- regression: existing query plans and single-service mutation tests unchanged (repo suite)

Determinism note: base must fail reliably. Cases 1/2/6 fail deterministically at base (a1 and a2 are sent in one request, so the values can never be 1,2,3). Cases 3–5 depend on races at base; to make them fail reliably the fake service of the *later* mutation should record whether the earlier lookup has already happened (assert on the recorded log, not on timing); if a base run could still pass by chance, combine each with a non-adjacent pattern that always fails at base.

## Requirement clauses (about 9)

1 root mutation fields run serially in document order across services; 2 example values 1,2,3 for `a1 b1 a2`; 3 a field starts only after the previous one is completely finished; 4 "finished" includes data fetched from other services for its result (boundary fields); 5 also when adjacent fields belong to the same service; 6 a failing field (service error or unreachable) does not stop later fields, which run in order; 7 their results are in the response together with the error; 8 the same ordering for mutation fields inside (nested) namespaces, in order of appearance; 9 namespaced example 1,2,3.

## Gates (G1–G12)

| # | Verdict | Evidence |
|---|---|---|
| G1 template to copy | PASS | no code in the repo orders steps; the only grouping is the per-service map in `routeSelectionSet`; query execution is fully parallel (execution.go:54-78) |
| G2 line-by-line port | RISK (low–medium) | the concept is public (Apollo federation query planner emits a `Sequence` of fetch groups for mutations; GraphQL spec §6.2.2), but in JS/Rust against a different plan model; nothing portable line by line into bramble's step/insertion-point executor |
| G3 forks / public PR | PASS | 19 pushed forks fetched, 0 related commits; `gh search code` nothing outside upstream |
| G4 all_used > 0 | RISK | 4/50; the known hidden submissions are all `@defer` (bramble-defer prechecks plagiarism list); a hidden submission on mutation ordering cannot be excluded |
| G5 obvious gap / official suite | RISK (medium) | a spec-compliance bug a gateway author might notice; no official test suite in the repo to copy |
| G6 architectural scope | RISK | 3 layers really required (planner ordering + namespace splitting, plan shape, executor phases/child completion/ctx); merge probably unchanged. All in one Go package (plan.go, execution.go), no template |
| G7 behavioural scope | PASS | one closed rule ("serial in document order") with 3 consequences (boundary completion, errors continue, namespaces); ~9 clauses, 253 words |
| G8 repo popularity | PASS | 513 stars, 4/50 |
| G9 library does the heavy part | PASS | gqlgen only calls `Exec` (executable_schema.go:163) and bramble executes the whole operation itself; errgroup gives no ordering. Contrast bramble-defer (gqlgen transport) |
| G10 first attempt wrong at runtime | RISK (not DROP) | naive fix "if mutation, run root steps one by one": (a) still sends `a1`+`a2` in one request (plan groups non-adjacent same-service fields) → 1,2,3 wrong values; (b) order follows `ctx.Services` map iteration → differs between runs; (c) if each step gets `q.group.Wait()`, `errgroup.Wait` cancels `q.ctx` → every later mutation fails with "context canceled" (only visible when run); (d) calling `executeRootStep` synchronously before the results reader starts blocks forever on the unbuffered channel (hang, only visible when run); (e) child boundary steps of mutation k are spawned on the group and race with mutation k+1 unless the phase waits for its whole subtree; (f) namespaced mutations stay one step per service (filterSelectionSetByLoc); (g) "stop on first error" variant drops later mutations. (c), (d), (e) are independent and surface only by running; (a) and (f) are readable from the code by a careful agent. Honest risk: an agent that reads `errgroup` docs and writes a phase loop with a fresh group per phase may be green on the first or second run |
| G11 one-way feature vs coordination | PASS (with risk) | changes how planner and executor coordinate (ordering, shared context, completion of child subtrees), not one new branch. Run-length estimate stays uncertain: the change is probably 150–300 lines |
| G12 prechecks prediction | n/a | not pushed (pilot; no platform in this stage) |

## Risks

- Run length (main risk): bramble-defer on the same repo stopped at 170K; this change is smaller in lines and the executor is easy to read. Lesson table: "một điểm quyết định" / "luồng boundary step chỉ đường" patterns may repeat. Expected pilot result honestly 100–250K; only the runtime traps in G10 (c)–(e) can stretch it. Decide by the trial rollout, not by this estimate.
- Spec nuance on namespaces: per the GraphQL spec only root fields are serial; serial execution inside `@namespace` mutation types is a Bramble-specific promise (justified by docs/federation.md:84). Stated explicitly in the description, so tests are fair; a reviewer could still call it an extension.
- Error clause: with a non-null mutation field, a failure nulls the whole `data` (bubbleUpNullValuesInPlace), so "their results are still in the response" only holds for nullable fields. Tests must use nullable fields for the error case; consider adding "nullable" to the sentence if a reviewer flags it.
- Clause 4/5 (adjacent same-service fields where the first needs a boundary lookup) forbids batching adjacent same-service fields when the earlier one has cross-service sub-fields; tests must exercise it or the clause promises more than tested.
- Base-fail determinism for the race-based cases (3–5): design the fake services so the assertion uses a recorded log; pair with a non-adjacent pattern.
- Existing plan tests compare `RootSteps` JSON; a plan-shape change must keep them green (solution constraint, not a test concern).
- Overlap with the sibling pilot `bramble-partial-errors/`: both touch execution.go; scopes disjoint (this task does not change error messages/paths). Only one of the two should go forward to Scope Gate on this repo at a time.
