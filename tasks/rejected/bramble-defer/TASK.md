# Task: Support @defer in federated queries (movio/bramble)

- Repo: https://github.com/movio/bramble (MIT, Go)
- Commit: 9d65ab408436f0c99fa86fcfbae9b1beb337e90a
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all 4/50, mine 0/12, checked 2026-12-09 (`slots.sh usable`); `slots.sh need movio/bramble` printed nothing on 2026-12-09.
- Title: Support @defer in federated queries
- Language: go — Category: feature_request
- Challenge ID: kh74j10v2fjt9ek3s8ndj2wh8x8krj54 (version kd7881k8112zeyy9x8jfrjwhgd8krpem, platform v0) — https://shipd.ai/quests/olympus/challenges/kh74j10v2fjt9ek3s8ndj2wh8x8krj54

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`). The gtx output (`desc-vi/description.gtx-raw.md`) dropped half-sentences, so the English text was translated by hand (allowed by the user, 2026-12-09). 330 words (+5 title).

See `description.md`.

## Duplicate checks

Keywords: `@defer`, defer, incremental delivery, `incremental`, `hasNext`/`HasNext`, `MultipartMixed`, `multipart/mixed`; functions touched: `allowedDirective`, `Exec`, `Router`, `createSteps`/`extractSelectionSet`, `executeChildStep`, `mergeExecutionResultsRec`, `formatResponseDataRec`; current error `Unknown directive "@defer".`

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `code_check.sh` on `@defer`, `incremental`, `MultipartMixed`, `hasNext\|HasNext`: no hit in HEAD, history, branches (clone with 21 fork remotes fetched); `git log --all -G'@defer\|"defer"'` empty. merge.go:385 `allowedDirective` drops `defer`; gateway.go:50-56 has no multipart/mixed transport; repro: query with `@defer` → `input:1:29: Unknown directive "@defer".` |
| 2 | removed on purpose | no | no commit adds/removes defer; docs/federation.md "Restrictions" lists only `schema` and Subscription |
| 3 | PRs by keyword | none | `dup_search.sh movio/bramble "defer" "mutation order" "serially"`: only #310/#243/#102 (Go `defer` keyword matches: fragment spreads, crypto bump, data race) |
| 4 | code of other PRs | none | `pr_code_check.sh` over plan.go execution.go executable_schema.go gateway.go execution_result.go format.go merge.go with `--grep '@defer\|[Dd]efer\(\|"defer"\|HasNext\|[Ii]ncremental\|MultipartMixed\|multipart/mixed'`: ~300 PRs scanned, 76 overlap, 0 grep hits (full output: scratchpad `ideas/bramble/pr_code_check_full.txt`); cross-check: fetched all 261 `refs/pull/*/head` and grepped each PR's diff from its merge-base locally: 0 hits. Open PRs (#342, #324, #295, #217, #169) unrelated |
| 5 | similar issues | none | full list of 80 issues (all states): nothing on defer/incremental delivery; nearest: #23 subscriptions (different feature) |
| 6 | design decisions | none against | no Discussions hit; no non-goal about defer |
| 7 | ecosystem / forks | none copyable | 50 forks listed (`gh api repos/movio/bramble/forks`), 21 pushed after creation, all fetched as git remotes, every fork-only commit listed: no defer work (SundaeSwap has subscriptions, dkuryakin `@common` shared types — different features). `gh search code '"_bramble__typename" "@defer"'` and `... HasNext`: no results. nautilus/gateway has no defer; graphql-go-tools has a different resolve/postprocess architecture (not copyable). gqlgen provides only the multipart envelope (`transport.MultipartMixed`) |
| 8 | this project | none | `grep -ril bramble */TASK.md */*/TASK.md`: no hit |

## Layers to change

1. Schema merge: keep `@defer` in the merged schema (query validation, introspection).
2. Transport: multipart/mixed incremental delivery through the gateway router (must win over POST), streaming response handler ending with nil.
3. Planner: split the operation into the initial selection and deferred fragments (path of response keys, parent type, label, `if`), plan the deferred fields per owning service (boundary lookups for boundary parents).
4. Executor: run deferred boundary steps (and nested hops) from the ids of the initial result, after the initial payload is sent.
5. Result shaping: initial payload without deferred selections; one payload per fragment per object with list-index paths; null bubbling and errors scoped to the payload; formatting of objects whose selection became empty.
6. Non-incremental requests unchanged (full response), `@defer` never forwarded downstream.

## Behaviours the tests cover (one per line)

- cross-service deferred field arrives after the initial payload; the initial part is read while the downstream resolver is still blocked (channel, no sleeps)
- payload granularity: one entry per object in a list, `path` with list index, `label`
- fragment spread with `@defer`, no label (no `label` key), aliases in path and data
- deferred field from the parent's own service (boundary parent) and from a non-boundary object (`info`)
- deferred fields that need a further boundary hop (reviews → people)
- `@defer(if: $var)` with false → fields in the first part, nothing deferred
- request without `multipart/mixed` → one JSON response with every field, no `hasNext`
- downstream error for a deferred field → only in that fragment's entries, data `{"boxOffice":null}`
- non-null deferred field null → entry `data` null with an error, initial unaffected
- `@defer` never sent downstream (all tests)

## Requirement clauses (about 15)

1 `@defer` on inline fragments and spreads, with `label` and `if`; 2 multipart/mixed response when Accept includes it; 3 first part `{"data","hasNext":true}` without deferred fragments; 4 first part sent without waiting for deferred-only requests; 5 later parts `{"incremental":[...],"hasNext"}`; 6 one entry per fragment per object; 7 entry `data` only the fragment's fields; 8 `path` response keys + list indices; 9 `label` when present; 10 last part `hasNext: false`, order/grouping not fixed; 11 three source cases (other service, own service incl. non-boundary parent, extra boundary hop); 12 `if: false` not deferred; 13 downstream errors only in the fragment's entries; 14 null propagating to the fragment's object → entry data null with error; 15 plain JSON request → complete response; 16 `@defer` never forwarded.

## Risks

- Run length: the reference solution is about 470 new lines (one new file plus small edits in 5 files) and reuses the existing boundary-step machinery; a strong agent may finish well under 500K tokens. Local rollout must decide.
- Clause count is at the upper limit (about 15–16); a "too many requirements" verdict would mean dropping the null-propagation or the non-boundary-parent case.
- The existing `TestIntrospectionQuery/directive` pins the list of directives; adding `@defer` to introspection breaks it, so the solution updates that test's expectation (solution.patch touches one existing test file → local WARN). An agent that exposes `@defer` must do the same; an agent that hides it from introspection also passes.
- Nested `@defer` inside a deferred fragment, `@stream`, mutations and root-level deferred fragments are not specified and not tested.
