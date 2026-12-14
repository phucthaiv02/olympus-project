The Olympus Process
(Chép từ https://shipd.ai/quests/olympus/docs/process ngày 2026-12-09.)
01
The flow
The other tab covers what a submission is made of. This one covers what you run and in what order. Each step unlocks the next, and the steps get more expensive as you go. Never spend on a later step while an earlier one is failing.

01
Prechecks. Fast checks on each piece of your submission. Everything else is locked until these pass.
02
Scope Gate. A go or no-go on the task itself, before you spend on the expensive steps.
03
The build. Your Dockerfile becomes the image that every later step runs inside.
04
Quality checks. Your tests and solution actually run, plus deeper reviews of the tests, solution, and task prompt.
05
Agent rollouts. Agents take real shots at your challenge to measure difficulty and fairness.
06
Trial QA. Confirms every rollout was graded correctly.
07
Submit. Once every criterion is green, Trial QA included, submitting accepts and pays it right away.
The “Submission criteria” panel on your submission tracks all of this live. When everything there is green, you can submit.

02
Prechecks
Prechecks are the cheap, fast layer. They validate each piece of your submission on its own before anything expensive runs:

Repo: the URL and commit resolve, and the repo meets the requirements from the creation tab (stars, activity, language, license).
Problem and tests: the task prompt is well formed (length, formatting, no leftover URLs, matches its category), it isn't a near-duplicate of an existing problem, and the test patch is a valid diff with a working test.sh, no solution code, and no quest leaks.
Dockerfile: follows the Dockerfile rules from the creation tab (base image, /app workdir, dependencies installed at build time, no tests in the build).
Solution patch: a valid, cleanly structured diff.
Each precheck reports exactly what it found. Fix everything in one pass, then rerun; nothing downstream runs until they all pass and stay current. A warning isn't a failure: only failures block, but read each warning and confirm it's fine before moving on.

03
The Scope Gate
After prechecks pass, the Scope Gate reviews your task and gives a verdict: pass or drop. The quality checks later judge how good your submission is; the Scope Gate decides whether the task should exist at all, before you spend on the expensive steps. It digs into three things:

Duplicates on the platform: it takes the similar submissions the similarity check surfaced and compares them in depth, the actual tasks and what their solutions touch, not just the wording, to confirm whether yours genuinely stands on its own or reworks an existing one.
Already handled upstream: it investigates the repo's real history, PRs, issues, and discussions to check the capability wasn't already shipped, isn't sitting in an open PR, wasn't declined by the maintainers, and wasn't once removed on purpose.
Repo fit: whether the task belongs in this repo at all. A task that contradicts the repo's stated goals or philosophy is a drop, no matter how well it's written.
These are the take-care rules from the creation tab, verified for real, so do that homework before spending here. A drop means the idea needs rethinking, not rewording. A pass unlocks the rest of the flow.

04
The build
Everything from here on runs inside a Docker image built from your Dockerfile. One image, used everywhere: the checks that execute your tests, and every agent rollout.

Use the Build Image button before running quality checks. Two things to keep in mind:

The container runs with --network none, so anything your tests or the repo needs must be installed at build time.
If you change the Dockerfile, rebuild. Checks and runs always use an image that matches your current content.
05
Quality checks
This is where your submission actually gets exercised. Run them from the checks panel once the build is green. They run in three steps, each with its own Run Checks button, and a step starts only once the checks it depends on pass, so you never pay for a check whose inputs are already known to be broken. What each one does and what passing means:

Step 1: starts right away
Verify Tests: applies your test patch to the clean repo (no solution) and runs both modes. Passing means base passed and new failed, exactly the contract from the creation tab. If new passes here, your tests don't actually capture the missing behavior.
Verify Solution: applies your solution on top and runs both modes again. Passing means everything passes: your solution implements the task without breaking existing tests.
Verify Flakiness: runs the suites multiple times, with and without the solution, and fails if any test changes its result between identical runs. A flaky suite can't grade agents fairly, so this blocks everything downstream until it's fixed.
Task Prompt Quality: reviews the task prompt for templated structure, redundancy, and details an agent could find in the repo on its own, and suggests rewrites.
Step 2: starts after Verify Solution passes
Solution Quality: runs your solution in your environment on realistic inputs for every behavior the task prompt, the repo, and widely adopted engineering standards require. Each blocking issue gives the input, the expected output, what your solution returned, why, and a suggested change. Code-quality notes are listed too and do not block. It never sees your hidden tests.
Reward Hacking: agents in a solver's position, with neither your solution nor your hidden tests, try to get full marks from your grader without implementing the task: weakening the tests, faking results, or gaming the test runner. It blocks when one of them finds a hole in your tests or environment, and the report shows how it got through.
Step 3: starts after Solution Quality passes
Test Quality: runs your hidden tests in your environment, without your solution. Each blocking issue names a requirement no test checks or a test that rejects correct code, describes a realistic solution that gets through, says why, and suggests a change. Code-quality notes are listed too and do not block. It never sees your solution.
Read each output fully. These must pass and stay current before you can run agents: they're the most expensive step, and there's no point spending on them while a check is failing.

In the assessment? You're seeing a smaller version of this. The assessment runs fewer checks and skips several of these steps entirely to make your first pass faster and easier. Everything here applies once you're creating real submissions.
06
Agent rollouts
A rollout is one agent taking a real shot at your challenge: it gets your problem description, your repo at the pinned commit, and your Docker environment, writes a solution, and gets graded against your tests. Rollouts are how you see whether your challenge actually challenges agents, and they feed the submission criteria directly.

A minimum number of finished rollouts is required before you can submit. That is at least 4 on each of Orion and Vega (see Submission criteria in the other tab; Nova runs are optional), and the “Submission criteria” panel on your submission form shows your live count. Runs only count once they finish, so don't leave them for the last minute.

Quick checks vs full batches
A quick check is a single cheap run. Use it while you iterate: it tells you early whether agents understand the task and whether your environment holds up, without betting the wallet.
A full batch fires several runs in one go. Once you feel confident in your challenge, use it to rack up finished runs and see if you clear the bar.
The batch is also configurable from the same dialog, so you can set exactly which agents run and how many.
The banner above your runs reads the results as they land and tells you the next step: run a quick check, run the full batch, too easy, looks broken, or ready. Trust it over guessing.

How long they take
An Orion rollout takes about 40 minutes at the median, and a big repo or a genuinely hard task can push it up to 180 minutes. Kick off your runs, go do something else, and come back for the results; watching the progress bar doesn't make the agents type faster.

Read the results before you edit. Rollouts are pinned to the content they ran on. Editing any field after a rollout finishes marks it stale, it stops counting, and those tokens are gone. Same story for triggering more rollouts while a batch is still in flight: if those results force an edit, every rollout goes stale at once. One batch at a time, results first, edits second.
And read the fails: an agent failing because the task is hard is exactly what you want. An agent failing because a sentence was ambiguous is a Trial QA fail waiting to happen. If Orion solves it more than 25% of the time, the task is too easy for the bar; make it harder before spending the remaining runs. Vega may solve it as often as it does.

Each finished rollout also shows its sequence length — how much context the agent had to carry while working. Every Orion solve has to clear the context bar in the criteria panel, and when there are no Orion solves the shortest Orion run has to; the payout rises with the average of the Orion runs that solve it, or with the shortest Orion run when none does, so a batch of short Orion runs is a signal the task is smaller than it looks, even when every run fails.

07
Trial QA
Your tests grade every rollout, and Trial QA checks that each grade is right. A rollout can be misgraded two ways: a wrong pass (a false positive), where a solution that doesn't meet the task gets through your tests, or an unfair fail (a false negative), where a valid solution fails because a test demands something the task never asks for. Both distort your pass rate.

Trial QA reviews every graded rollout, passing and failing, including whether each test a rollout failed is fair. It costs 30 tokens, which covers up to 12 rollouts (the required batch is 4 Orion + 4 Vega), plus 5 for each rollout beyond the 12, and the button shows the exact price. It powers the “Trial QA” criterion, which fails when any rollout is misgraded or the review finds a blocking problem in your tests, task prompt, or environment.

Two things to get right:

It opens once your rollouts meet the bar. You can run it when Orion and Vega have their four rollouts each and the pass rates are in range: Orion at most 25% (Vega at any rate), with at least one solve between them. It covers the graded rollouts that exist when you trigger it. New rollouts stale it, and the re-check reviews only the new rollouts; an edit to the task stales everything. If it passes but could not review every rollout, run it once more before submitting: there is no charge, and it reviews only what is left.
If it fails, fix what the report names. Each finding says what is wrong, where, and the change it needs, as feedback you can copy. A gap in your tests: strengthen them so a wrong solution can't pass. A test that asserts something the task prompt doesn't require: relax the test or state the requirement. Then rerun agents.
08
After you submit
Submitting locks your submission for editing. You can submit only once Trial QA has passed, and submitting accepts and pays it right away: nobody reviews it afterwards. An accepted submission is what counts: payout, bonus tokens, and your acceptance stats.

So everything that decides acceptance happens before you submit: read your runs, fix what the checks and Trial QA surface, and submit something you've already checked yourself.

09
Tokens and staleness
Running checks and rollouts consumes tokens:

New contributors start with an initial token balance.
Accepted submissions earn bonus tokens.
Tokens replenish hourly based on your contributor tier, determined by your acceptance rate and number of accepted submissions.
Costs generally follow the flow: prechecks are the cheapest, agent runs the most expensive; another reason to follow the order.
Running checks on every small tweak will drain your balance fast.
Staleness
Every result is tied to the exact content it ran on. Edit any submission field after a check or rollout has completed and that result goes stale: it no longer counts, and it must be rerun before you can submit, which costs tokens again.

Rollouts are also pinned to the agent line-up they ran under. When we update the agents (a new model or harness behind Orion), rollouts from the previous line-up stop counting toward the bar, and the Trial QA that reviewed them has to be run again.

That's what keeps results trustworthy: a green check always describes your current submission. Batch your edits: fix everything in one pass, then rerun once.

10
FAQ
How long does a submission take?
Putting a submission together typically takes 3 to 6 hours: the repo, the description, tests, solution, and Dockerfile. Expect to spend more time on top of that iterating with the checks and fixing what they flag if the submission still needs work. That iteration is normal, not a sign you did it wrong.

Where do I see my tokens?
They're in the header on every page: your live balance and your tier. Click the badge for the full breakdown, your cap, your hourly drip rate, and the countdown to the next drip. The Progression page shows the bigger picture from there: the tier ladder and what the next tier takes. How tokens are spent and what stales them is covered in the section above.

Do failed runs get refunded?
Refunds happen only when the failure is on our side: if a check or run dies from an infrastructure issue rather than your content, the tokens come back automatically, with nothing to file.

What if a check or run is wrong?
Fix what the report names and rerun. Authors cannot contest a check, Trial QA or an agent run. An admin can override a failing check or scratch a run when a finding is a false positive.

Can I claim or reserve a repo?
No. There is no claiming, no reservations, and no bounty splitting: every accepted submission earns its full payout, and multiple contributors can build tasks from the same repo. Before investing hours in one, run it through prechecks to confirm it's eligible, and know that a heavily-used repo makes it harder for a new task to clear the duplicate check and the Scope Gate.
