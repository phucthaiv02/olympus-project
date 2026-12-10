# Task: Support coroutining with freeze/2, frozen/2 and dif/2 (ichiban/prolog)

- Repo: https://github.com/ichiban/prolog (MIT, Go)
- Commit: 6375564ab31421106e3e1d727e4c0274750cfcd7 (`main`, 2024-10-15; pin to `main`, not the `v2` branch)
- Challenge ID: kh7b3cj7gekp269ey5kq7xjq4s8krca9 (version kd790zexxzepxy4mrwtdd2g3dn8ksw95, platform v0) — https://shipd.ai/quests/olympus/challenges/kh7b3cj7gekp269ey5kq7xjq4s8krca9
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all 1/50, mine 0/12, checked 2026-12-09 (`slots.sh usable`); `slots.sh need ichiban/prolog` printed nothing on 2026-12-09.
- Title: Support coroutining with freeze/2, frozen/2 and dif/2
- Language: go — Category: feature_request

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`). The English text is the gtx output (`desc-vi/description.gtx-raw.md`) with 11 lines hand-fixed where gtx mistranslated: "hợp nhất" became "fusion spell"/"union"/"merge", "điểm lựa chọn" became "selection point", "kiểm tra lại" became "retested". No other hand edits (per CHECKLIST mục 2). 322 words incl. title; written as a bug report (symptom, example, expected result) per CHECKLIST mục 2.

See `description.md`.

## Duplicate checks

Keywords: freeze, frozen, `dif(`, attributed, put_attr, coroutin, when/2, constraint, clpfd, wakeup, suspend, cleanup.

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `code_check.sh` + `git grep` over all 161 remote branches incl. `v2`: only "not implemented" comments: `interpreter_test.go:136-142`, `:248`; `engine/builtin.go:2870` ("we don't have attributed variables (yet)"); `engine/env.go:37` (`// attributes?`) |
| 2 | removed on purpose | no | no commit adds/removes freeze/dif |
| 3 | PRs by keyword | none | `dup_search.sh` + title grep over all 167 PRs: only unrelated hits (#191 length, #292 Modules, #222 succ, #349/#352 v2, #240 "modif") |
| 4 | code of other PRs | none | `pr_code_check.sh` over env.go vm.go promise.go term.go builtin.go (~200 PRs, 82 overlap): only #120 "Env" (merged), which added the `// attributes?` placeholder |
| 5 | similar issues | none | `issue_check.sh show` #191 #292 #222 #202: no request for or refusal of coroutining |
| 6 | design decisions | none against | no CONTRIBUTING; ARCHITECTURE.md, README, wiki: no non-goal |
| 7 | ecosystem / forks | none | 13 forks with later pushes listed (`gh api repos/ichiban/prolog/forks`); `gh search code "freeze"/"attributed"` in gitrdm/prolog_scripting and ccamel/prolog: no hit; `gh search code "freeze/2"` only the repo's own comments |
| 8 | this project | none | `grep -ril ichiban/prolog */TASK.md`: no hit |

Not checked: the `v2` branch is the maintainer's active rewrite; it has no freeze/dif, but Scope Gate may still weigh it.

## Layers to change

1. `engine/env.go`: per-variable delayed goals in the persistent Env, separate from bindings; `unify`/`bind` detect binding and aliasing of such variables and queue wake-ups.
2. `engine/vm.go`: run pending goals after head unification (rules at `opEnter`, facts only reach `opExit`) and after builtins/Go predicates, keeping cut and exceptions intact.
3. `engine/promise.go`, `engine/builtin.go`: interaction with `Negate`, `Call/N`, `Catch` (catcher unification), `FindAll`, `CallNth`.
4. `engine/builtin.go`: `freeze/2`, `frozen/2`, `dif/2` (re-suspension needs a unifiability test); `renamedCopy` for `copy_term/2`.
5. `interpreter.go` / `bootstrap.pl`: registration.

## Behaviours the tests cover (one per line)

- `freeze(X, G)` with nonvar X calls G immediately
- `freeze(X, true), var(X)` succeeds; G waits until X is bound
- order: `freeze(X,write(a)), write(b), X=1, write(c)` prints `bac`
- wake-up through head unification of a fact and of a rule (`wafter`)
- failing woken goal fails the binding and backtracks into alternatives
- exception from a woken goal is caught by an enclosing `catch/3`
- several goals on one variable run FIFO
- var-var aliasing wakes nothing; both goal sets run once bound
- wake-up inside `\+`, `findall/3`, `call/N`
- backtracking removes bindings and freezes added after the choice point
- `frozen/2`: `true`, exact conjunction for one/two goals, term_variables order
- `dif/2` immediate cases (`dif(a,b)`, `dif(a,a)`, `dif(X,X)`, `dif(f(X),g(Y))`)
- `dif/2` delayed cases: partial binding success/failure, aliasing, `member` enumeration
- `copy_term/2` copies delayed goals; original and copy wake independently
- existing suite passes unchanged

## Requirement clauses (about 15)

1 freeze immediate when nonvar; 2 delay and Var stays a variable; 3 wake right after the binding unification, before the next goal; 4 from `=/2`, head unification (facts too), and inside `\+`/`call/N`/`catch/3`/`findall/3`; 5 FIFO order; 6 aliasing wakes nothing until the shared variable is bound; 7 failing woken goal fails the binding; 8 exception propagates from the unification; 9 backtracking undoes binding and later freezes; 10 `frozen/2` conjunction form and `true`; 11 `dif/2` immediate fail on `==`; 12 `dif/2` permanent success when not unifiable; 13 `dif/2` re-check on binding/aliasing and fail when identical; 14 `copy_term/2` copies delayed goals, independent wake-up; 15 no change for programs not using them.

## Risks

- freeze/frozen/dif are de facto standard (SWI, SICStus, Scryer), not ISO core; justification rests on the repo's own commented tests and "(yet)" comments.
- `freeze/2` alone is probably too easy (>40% solve); `dif/2`, fact wake-ups, `\+`/`findall`, exact `frozen/2` output and `copy_term/2` are what should bring Orion to 20–35%. Estimate only; local rollout must decide (target 500K).
- `frozen/2` output form (unqualified `freeze(V,G)`, SWI uses `user:G`) is pinned by the description; `findall`/`assert` copying of attributes is unspecified and must stay untested.
- Several valid designs exist (wake at `opExit` vs in the continuation): tests must check behaviour only, never internals.
- Go binaries are blocked on this Windows machine; tests must be verified in Docker.
- `main` has been static since 2024-10 while `v2` is active: Scope Gate may count that against the task.
