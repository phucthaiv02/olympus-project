# Task: Report all-goroutines-asleep deadlocks in native LLGo programs (xgo-dev/llgo)

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go, 869 stars, last commit 2026-12-09; `repo_check.sh` OK 2026-12-10)
- Commit: 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (2026-12-09, same as `llgo-trimpath`)
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all_used 1/50, mine 1/12, checked 2026-12-10 (`slots.sh usable`; `slots.sh need xgo-dev/llgo` prints nothing, so still fresh)
- Title: Report all-goroutines-asleep deadlocks in native LLGo programs instead of hanging
- Language: go — Category: bugfix
- Status: PILOT (stage 1 only). No test.patch / solution.patch yet: run the trial rollout (`local-rollout`) first; write tests and solution only if it reaches ≥ 250K (skill rule, ≥ 500K to go straight to quality-check).

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy `desc-vi/description.vi.md`); raw gtx output `desc-vi/description.gtx-raw.md`. 325 words (335 with title), 14 requirement clauses (counted by hand below).

`uv` is not on PATH on this machine, so `make_description.py` was run with the system Python 3.12 (`python .claude/skills/task-generator/scripts/make_description.py ...`, same script, no extra deps). Two earlier gtx passes truncated long Vietnamese sentences (the list of blocking operations and the timer list were dropped); the Vietnamese was split into short sentences and retranslated (third pass is the raw file).

Hand fixes to the gtx output (meaning/grammar only):
- "The program built with LLGo for the native target hangs" → "Programs built with LLGo for native targets hang"
- "Builds with `llgo build` stand still until killed." → "The binary built with `llgo build` sits still until it is killed."
- "on the channel, including channel nil and `range` rings on the channel" → "on a channel, including a nil channel and a `range` loop over a channel"
- "Blocked in `select`, including `select {}`, is also pending." → "Being blocked in `select`, including `select {}`, also counts as waiting."
- "Wait for `Lock` or `RLock` ..., wait in ... too." → "So does waiting for `Lock` or `RLock` ..., or waiting in ..."
- "the defer functions do not run and `recover` cannot block it" → "deferred functions do not run and `recover` cannot stop it"
- "Do not report wrongly." → "It must not be reported by mistake."; "A Goroutine" → "A goroutine"
- "When there is a timer that has not yet reached time, it will not notify." → "While a timer has not fired yet, it is not reported either."
- "Programs that previously used timer, ..." → "Programs that used timers, ... earlier ..."
- "exchange many times through the channel, `select`, mutex," → "exchange values many times through channels, `select`, mutexes,"

## Verified facts at the pinned commit (read in `llgo/`)

- Blocking forever on native: `chanBlockForever` (`select {}`, nil channel) parks in an endless loop with no check: `runtime/internal/runtime/chan_sync_hosted.go:74-82`, `chan_sync_address.go:455-463`. Ordinary channel waits (`z_chan.go` `newChanWaiter`/`wait`, select at ~`z_chan.go:910-980`) park on a futex/condvar, with a lock-free fast path (`useFast`/`parkFast`), and never check anything either.
- The only native deadlock check: `releaseGAndCheckDeadlock` (`runtime/internal/runtime/proc.go:131-139`) fires only when the goroutine count reaches 0 after `main` called `Goexit` (`proc_atomic.go` packs count + mainExited bit in `sched.gstate`).
- `fatal error: all goroutines are asleep - deadlock!` exists only on Wasm: `proc_wasm.go:139`, `proc_wasm_workers.go:567`, `host_events_js.go:57`, checked by `dev/test_wasm_single_worker.sh:327-335`. The Wasm check is "run queue empty" in a cooperative scheduler; native has no run queue (1:1 pthreads, `README.md:40`).
- `fatal()` on native prints `fatal error: <s>` and calls `exitPanic()` → `c.Exit(2)` (`fatal_default.go`, `panic_exit_default.go`), so the output format and exit code already exist.
- System goroutines are already excluded from the count via `MarkSystemGoroutine` (`proc_pthread.go:250-259`): finalizer (`lib/runtime/mfinal.go:275,309`), GC worker (`lib/runtime/gc_worker.go:69`, `runtime/z_gc.go:178,207`), timer scheduler (`lib/runtime/time_heap_llgo.go:174`), unique cleanup (`lib/runtime/unique_runtime_llgo.go:25`). The signal reader (`lib/runtime/signal_llgo.go:162`) is not marked and blocks in `read`.
- `time.Sleep` is a channel receive: `timeSleep` creates a 1-buffer channel, starts a runtime timer and does `<-done` (`lib/runtime/time_heap_common_llgo.go:44-58`); the timer scheduler (a system G) sends on it from `timeSleepWake`. Same for `time.After`/`Timer.C`.
- `sync.Mutex`/`RWMutex` waits go through `semaAcquire` (`lib/runtime/sema_llgo.go:17-60`, Linux implementation `sema_address_llgo.go:11`, futex address wait), with spinning; `WaitGroup.Wait` through `semaAcquireWaitGroup` (`synctest_sema_llgo.go:21`); `Cond.Wait` through `sync_runtime_notifyListWait` (`sema_llgo.go:211-231`, pthread condvar).
- `testing/synctest` already tracks durable blocking inside a bubble (`runtime/internal/runtime/synctest.go`: `SynctestWaiter.Block/Wake`, `running` counter, "deadlock: all goroutines in bubble are blocked"), hooked at channel waits (`z_chan.go:327,920`), `chanBlockForever`, `notifyListWait`, and `semaAcquireWaitGroup` — but only when the goroutine is in a bubble; mutexes and syscalls are deliberately not counted as blocked there (`synctest.go:15-18`), and timers are fake (time jumps forward).
- Behaviour of base: not executed (no Docker in this stage). The hang is inferred from the code paths above; the trial rollout / quality-check must confirm `<-ch`, double `Lock`, `wg.Wait`, `select{}` hang at base.

## Duplicate checks (2026-12-10)

| # | Check | Keywords / paths | Result | Evidence |
|---|---|---|---|---|
| 1 | code in repo | `code_check.sh` "all goroutines are asleep", "checkdead", "deadlock!", "MarkSystemGoroutine", "asleep"; manual read | not implemented on native | HEAD hits only Wasm files and `dev/test_wasm_single_worker.sh` (see facts above); native has only the main-Goexit case. `code_check.sh` history part (`git log -S` over the whole repo) did not finish within the session; replaced by path-limited `git log -S` below |
| 2 | removed on purpose | `git log -S "all goroutines are asleep" -- runtime dev`, `git log -S releaseGAndCheckDeadlock -- runtime`, `git log --grep` | no deliberate removal | adds: 407af0e0d, 2a9570e86, d27386fbc, ffde80e54 (all Wasm). Only removal: 568117b2f "feat(wasm): make WAMR threads the default W32 profile" deleted `proc_wasip1.go` and its WC32 `scheduler-deadlock` CI case as a side effect of dropping the single-worker wasip1 profile; the commit message does not discuss deadlock detection. 01395458d/7595daf24/bcf62356b/e32c4e94e only refine the main-Goexit accounting |
| 3 | PRs by keyword | `dup_search.sh xgo-dev/llgo` "deadlock", "all goroutines are asleep", "checkdead", "hang forever", "select{}", "blocked goroutines" | none does this | "all goroutines are asleep": #2192 (closed, Wasm single-worker scheduler), #3140 (merged, Wasm PCLN). "deadlock": fixes of internal runtime deadlocks (#2481, #2575, #2358, #2781, #3072, #3253), #3251 (worker pool; its "deadlock detection" = main-Goexit check). Others unrelated |
| 4 | code of other PRs | `pr_code_check.sh --limit 300 --grep "all goroutines are asleep" --grep checkdead --grep releaseGAndCheckDeadlock --grep MarkSystemGoroutine` on proc.go, proc_atomic.go, proc_pthread.go, chan_sync_hosted.go, sema_llgo.go, time_heap_llgo.go | no PR implements it | 17 overlapping PRs; only #3251 (merged) adds `releaseGAndCheckDeadlock` (Goexit case); hybridgc PRs #3262/#3284 (open) add `MarkSystemGoroutine` for a new GC worker. Open #3317 (2026-12-09, joeykchen) rewrites select in `z_chan.go` (+186/−289) for uniform case choice: same file, different mechanism, no deadlock/accounting code (`gh pr diff 3317` grep: only existing synctest lines) |
| 5 | similar issues | `dup_search.sh` issues; `issue_check.sh show` #2780, #2676 | none asks for it | #2780 (open) = RWMutex/GC stress timeouts in GOROOT tests, fixed by #2781/#3072, not detection; #2676 (closed completed) = Wasm Goexit under WAMR |
| 6 | design decisions | Discussions (in `dup_search.sh`: none), README, CONTRIBUTING, `doc/` non-goals | nothing against | only `doc/syscall-intrinsics-proposal.md` has a Non-Goals section (unrelated). The runtime already reports the same message on Wasm and the Goexit variant on native, so the behaviour is wanted |
| 7 | ecosystem / forks | 40 newest forks; branches of the 12 most recently pushed (KenoAIStaging, ma6174, joeykchen, go-wyvern, h0rn3t/gopacabra, Guo-astro, cpunion, zhouguangyuan0718, MeteorsLiu, 015stray91, mars01pi, Long-HaiPeng) grepped for dead/asleep/checkdead/block/hang; `gh search code "all goroutines are asleep"` | none | branch hits are unrelated (cpunion `codex/gc-blocking-waits-20261011` = "yield between individual explicit collection cycles", `codex/*wasm-blocking-primitives*`, `fix/blocks-findloop-seen`); code search finds only upstream `host_events_js.go`. Go's own `checkdead` is not portable (M/P scheduler accounting) |
| 8 | this project | `grep -ril "xgo-dev/llgo" */TASK.md */*/TASK.md` | different features | `llgo-trimpath` (-trimpath, pushed to platform, local rollout FAIL 163K) and our accepted `//llgo:link` int128 task (`recovered/llgo-link-type`); neither touches goroutine blocking |

## Layers to change (files read)

1. Goroutine accounting (`runtime/internal/runtime/proc.go`, `proc_atomic.go`, `proc_pthread.go`, `g.go`/`runtime2.go`): a blocked-count next to the existing live count in `sched.gstate`, the check itself, and triggering it when a goroutine parks and when the last running one exits (`releaseGAndCheckDeadlock` path, worker-pool reuse in `proc_pool_native.go`).
2. Channel and select parking (`z_chan.go` `newChanWaiter`/`wait`/`finish`, select; `chan_sync_hosted.go`, `chan_sync_address.go`, `chan_sync_linux.go` including the lock-free fast path and `chanBlockForever`): mark blocked before parking, and have the waker restore "running" before publishing the wake so a hand-off never shows a transient all-blocked state.
3. Sync semaphores (`runtime/internal/lib/runtime/sema_llgo.go`, `sema_address_llgo.go`, `synctest_sema_llgo.go`): Mutex/RWMutex `semaAcquire` (spin + futex), `WaitGroup` wait, `Cond` notify list; same blocked/wake protocol across the package boundary (`lib/runtime` → `internal/runtime`).
4. Timers (`lib/runtime/time_heap_llgo.go`, `time_heap_common_llgo.go`, `time_sched_linux_llgo.go`): "a timer is pending" must block the report; the scheduler must count as running while a fired callback executes (AfterFunc, Sleep wake) and re-run the check after the last timer fires without waking anyone.
5. System goroutines and output (`MarkSystemGoroutine` users, `signal_llgo.go`, `fatal`/`exitPanic`): service goroutines are neither running nor blocking; goroutines in syscalls/C stay running; fatal path prints the line, no defers, exit 2.

Copyable template risk: the synctest bubble (`synctest.go`) is a partial template for layers 2–3 (Block/Wake hooks at the same sites, "restore before wake" rule). It does not cover mutexes, real timers, service goroutines, goroutine exit or the fast path, and it serializes on one bubble lock.

## G1–G12

| # | Verdict | Evidence |
|---|---|---|
| G1 template | RISK | Wasm detection is a different model (run queue, not portable). synctest bubble accounting is a partial template (Block/Wake at chan, select, Cond, WaitGroup sites) — an agent can generalize it; mutexes, real timers, exit trigger and fast path have no template (`synctest.go:15-18` says mutexes deliberately stay active) |
| G2 port from reference | PASS | Go's `checkdead` counts idle Ms/Ps and walks allgs; LLGo has 1:1 pthreads without a scheduler, so nothing ports line by line |
| G3 fork PR/branch | PASS | check 7: no fork branch or code search hit |
| G4 all_used > 0 | RISK (low) | 1/50 = our own accepted int128 task; `llgo-trimpath` also pushed (different feature, Scope Gate PASS 0/155 overlap) |
| G5 obvious gap | RISK | "native has no deadlock detection" is an obvious gap for anyone comparing with Wasm; no official test suite to copy, but Go's `$GOROOT/test` has deadlock programs |
| G6 ≥ 3 layers | PASS | 5 layers above, each needed for the same report (chan alone misses Mutex/WG/Cond; without timers Sleep gives false reports; without exit trigger "last goroutine exits" hangs) |
| G7 behaviour scope | PASS | one closed rule (report iff all goroutines blocked on a closed list of operations and no timer pending; syscall/C = running), 14 clauses, 325 words |
| G8 famous / full repo | PASS | 869 stars, 1/50 |
| G9 dependency does the heavy part | PASS | runtime is LLGo's own; bdwgc/pthreads give no deadlock detection |
| G10 first attempt fails at run time | PASS (to be measured) | Plausible first version: global atomic blocked counter, `++` before parking in channel wait/select/`chanBlockForever`, `--` after waking, fatal when blocked == live count. Runtime-only failures: (a) `time.Sleep`/`time.After` are channel receives fed by the timer system G, so a program that only sleeps is reported as deadlocked (false fatal) until pending timers are considered; (b) decrementing after wake instead of by the waker before the wake gives transient all-blocked states on hand-off → intermittent spurious fatals in busy ping-pong / worker-pool programs, only under load; (c) checking only when a goroutine parks misses "main blocked, last worker exits" and "last timer fires, wakes nobody" → hang; (d) Mutex/RWMutex/WaitGroup/Cond go through futex/condvar semaphores in another package, not channels → still hang; Mutex spin path and `semaRelease` hand-off repeat (b); (e) AfterFunc window: timer removed from heap before its callback runs → false fatal unless the scheduler counts as running during callbacks; (f) `panic(...)` instead of fatal runs defers. (a)(b)(c)(e) are only visible by building with llgo and running programs; each llgo build is slow (runtime + std compile) |
| G11 one-way vs coordination | PASS | needs one shared state between goroutine lifecycle, channel/semaphore park/wake and the timer scheduler, with ordering rules between waker and wakee |
| G12 prechecks prediction | n/a | not pushed to the platform (pilot) |

## Behaviours the tests should cover (one per line)

- `<-ch` on an unbuffered channel in `main`, nothing else: stderr has `fatal error: all goroutines are asleep - deadlock!`, exit 2, within the test timeout
- send on unbuffered channel with no receiver; receive on nil channel; `range` over a never-closed channel after its values are drained
- `select {}` alone; `select` over two never-ready channels
- `sync.Mutex` locked twice; `RWMutex.RLock` while a write lock is held forever
- `WaitGroup.Wait` with a missing `Done`; `Cond.Wait` never signalled
- main blocked + worker goroutines blocked on each other (cycle of channels)
- deferred function in `main` does not print; `recover` in a deferred func does not stop the exit
- text printed to stdout before the deadlock is still present
- main blocked while a worker runs a CPU loop for ~300 ms then sends → normal exit 0
- main blocked while a worker computes then exits without sending → report after the worker exits
- `time.Sleep(200ms)` in main → normal; goroutine sleeps then sends → normal; `<-time.After(200ms)` → normal; `time.AfterFunc(200ms, send)` → normal; ticker loop counting 5 ticks → normal
- `time.Sleep` first, then `<-ch` with nothing else → reported (timer already fired)
- `time.AfterFunc` whose callback does nothing, then `<-ch` → reported after the callback
- worker blocked reading stdin (test closes/writes stdin after a delay) while main waits on it → not reported; finishes
- worker in a C call (cgo `sleep`/`usleep`) while main waits on it → not reported
- program that called `runtime.GC()` and `runtime.SetFinalizer` before blocking → reported
- stress: many goroutines ping-pong / worker pool over channels, `select`, Mutex, WaitGroup, Cond with many iterations → exit 0, never the fatal line (repeat several times)
- regression: existing `test/llgoext` main-Goexit tests keep their message

## Requirement clauses (14)

1 when all goroutines wait forever, print the fatal line to stderr right away; 2 exit status 2; 3 channel send/receive (nil channel, `range`) counts as waiting; 4 `select` incl. `select {}` counts; 5 `Mutex`/`RWMutex` `Lock`/`RLock` counts; 6 `WaitGroup.Wait`, `Cond.Wait` count; 7 fatal, not panic: no defers, `recover` cannot stop it; 8 earlier output kept; 9 a running goroutine prevents the report; 10 syscall or C function = running; 11 a pending timer (`Sleep`, `After`, `AfterFunc`, running `Ticker`) prevents the report; 12 report once the last running goroutine exits or the last timer fires and everything else waits; 13 earlier timers / `runtime.GC` / `SetFinalizer` do not suppress it; 14 busy programs over channels, `select`, mutexes, `WaitGroup`, `Cond` never get a false report.

## Risks

- Run length is the main unknown: synctest bubble accounting can be generalized; if the agent does that and adds a timer check, its first version may already pass. The trial rollout decides (< 250K → drop, Mode A).
- Flakiness: hidden tests mix timing (sleeps of 100–300 ms) with "must report" and "must not report" checks; use generous timeouts (≥ 30 s per program) and only lower bounds on time. Stress tests must be deterministic in their pass condition (exit 0, no fatal line).
- Test cost: every case is a separate `llgo build` (first build compiles runtime + std, ~minutes); group programs or build once with a mode switch via argv/env.
- Fairness: "right away" is not a measurable bound; tests must only use a generous timeout. C-function case needs cgo through llgo inside the image (works on the accepted int128 task image; confirm).
- Existing suite: a global check could fire inside the repo's own tests (e.g. tests that leave goroutines blocked while main waits on a stdin pipe or signal); quality-check must run the base suite with the solution.
- Open PR #3317 rewrites `z_chan.go` select; if it merges before submission the pinned commit is unaffected, but the reviewer may see overlap.
- Go divergence: stopped timers are not mentioned (gc may keep a stopped timer in its heap and then not report), so tests must not check stopped `Timer`s or stopped `Ticker`s followed by a deadlock.
