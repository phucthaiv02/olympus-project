# Task: Honor tree-sitter injection ranges in InjectionParser and Highlighter (odvcencio/gotreesitter)

- Repo: https://github.com/odvcencio/gotreesitter (MIT, Go)
- Commit: 37963aee13a16d7b2c57e7795e595ec759ffb902
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: 5/50 all, 0/12 mine, checked 2026-12-09
- Title: Honor tree-sitter injection ranges in InjectionParser and Highlighter
- Language: go — Category: feature_request
- Test output: junit_xml (`test.sh` in `test.patch`, mode 100755)
- `base` = `go test -p 1` over `.`, `internal/engine`, `internal/query`, `roottest/highlight`, `roottest/parse`, `roottest/query` (`grammars` left out: with `-p 2` inside a 2.5 GB container the engine and roottest/parse test binaries were OOM-killed, `signal: killed`, `checks/verify-manual-0335/tests-base-1.log`; the solution changes only a query string there, exercised through roottest/highlight), with `-skip` for two existing tests that fail on the clean checkout (`TestRustLineCommentTextEditUsesInvariantReuse`, `TestReleaseTokenInvariantFallbackLongestMatch` in roottest/parse: reuse statistics, "real edit bypassed reparsing"; seen failing on the Windows host both with and without the solution) and for the eight corpus-wide `TestIncrementalInvariantGate*` engine tests (the Python gate pushed the engine test binary past 2.5 GB and it was OOM-killed: `checks/verify-manual-0342/tests-base-1.log`, last test `TestIncrementalInvariantGatePython/python_large_indent.py`, `signal: killed`). `new` = `roottest/injection` (11 tests, own package so its `RegisterHighlighterInjection("html", …)` stays out of other test binaries).

## Description (English, `description.md`)

Vietnamese source: `description_vi.md` (copy in `desc-vi/description.vi.md`). The gtx output (`desc-vi/description.gtx-raw.md`) dropped the first paragraph after its first three words ("Let `InjectionParser` and") and has awkward wording ("painted like the Go operator", "the area after translation", "inner class"), so the English was written by hand from the Vietnamese, sentence by sentence (same as bramble-defer). 344 words (+8 title).

See `description.md`.

## Duplicate checks (2026-12-10)

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | code in repo | none | `git grep -i 'injection.combined\|include-children\|injection.self\|injection.parent'` at the pin: no hit; `git log --all -S'injection.combined'` and `-S'include-children'`: empty (5266 commits). internal/engine/injection.go:557 builds `[]Range{contentNode.Range()}`; highlight_injections_exec.go:65 slices `source[start:end]` |
| 2 | removed on purpose | no | no commit mentions combined injections or child exclusion |
| 3 | PRs / issues by keyword | none related | `gh pr list --state all --search` and `gh issue list` for injection, combined, include-children, injection.combined, blockquote, fence, "highlight injection", offset: only #1150 (adds `#offset!` for captures, bounds injected parses), #951 (keys injected queries by source), #957 (nil incremental result), #1614 (RootNodeWithOffset point add), #1752 (reuse included-range config), #24-era refactors; none touch child exclusion, combined injections, clipping or nested highlighter injections. Open field report #454 mentions highlighter injections only for admission routing |
| 4 | ecosystem / forks | none copyable | `gh search code "injection.combined" --language go`: gopad-dev/go-tree-sitter-highlight (port of tree-sitter-highlight over cgo bindings, different tree/query API), gsxhq/tree-sitter-gsx, ironpark/mako, laravel-ls, liamg/oriel, wharflab/tree-sitter-containerfile (query files only); no gotreesitter fork. Newest forks compared to main: jbunds 0 ahead, qiankunli 0, shrimalmadhur 0, gosuda 6 ahead (CI only) |
| 5 | this project | none | no other task folder on gotreesitter injections |

## Layers to change

1. Detection (internal/engine/injection.go, new internal/engine/injection_ranges.go): content range honoring `#offset!`, minus named children; `#set!` keys without value (presence check); grouping of `injection.combined` matches per pattern and language; document order.
2. Child parse (internal/engine/injection.go `parseInjectionRegion`): multi-range parse via included ranges, single range keeps the slice-and-rebase path; shared with the highlighter.
3. Highlighter (internal/engine/highlight_injections_exec.go): parse injected ranges in document coordinates instead of a contiguous slice, clip child highlights to the ranges, follow the injected language's own registered injection configuration (nested, intersected with the outer ranges, pattern bases stacked), keep the token-source and fragment-wrapper paths.
4. Built-in markdown configuration (grammars/markdown_injection_register.go): upstream query shape (no `@injection.start`).
5. Existing engine tests whose synthetic `content` node has a named `TEXT`/`expression` child now need `(#set! injection.include-children)` (injection_test.go, highlight_test.go, highlight_injection_timeout_test.go).

## Behaviours the tests cover (one per line)

- blockquote fence: two ranges with exact bytes and points, Go tree without errors, no leaf outside the ranges, `Node` = content node
- same through `ParseUTF16` (code-unit ranges)
- list-item fence: indentation excluded
- `injection.include-children` on one pattern keeps the whole node while another pattern in the same query excludes children
- `injection.combined`: one injection per language, ranges of all matches, one tree (function split across fences parses), first match's position and `Node`, separate trees per language; without the directive four injections
- combined + blockquote children
- `#offset!` on `@injection.content` (plain fence and blockquote fence)
- `ParseIncremental` after an edit: same ranges and same tree as a fresh `Parse`
- highlighter, built-in markdown: `> ` keeps `punctuation.special`, Go tokens colored (two calls)
- highlighter clipping: raw string across quoted lines split around `> `; `HighlightIncremental` equals `Highlight`
- highlighter nested: markdown fence inside markdown fence (plain and quoted)
- highlighter with `RegisterHighlighterInjection` (html → javascript): combined comment across two `<script>` elements, text between them uncolored, `#offset!` trims `(`/`)`

## Requirement clauses (14)

1 default region = content range minus named children; 2 each piece one range in document order with bytes/points (UTF-16 too); 3 one child tree over the ranges in document coordinates, no leaf outside; 4 `ParseIncremental` = fresh `Parse`; 5 blockquote/list-item example (`> ` and indentation excluded, Go tree clean); 6 `include-children` keeps the whole node; 7 `combined` merges matches of a pattern with the same language into one tree; 8 combined injection placed at the first match with its `Node`, one per language; 9 the two directives take no value; 10 `#offset!` honored; 11 highlighter follows the same rules (built-in and registered); 12 injected highlights stay inside the ranges; 13 nested injected configurations highlighted within the outer ranges; 14 `HighlightIncremental` = `Highlight`.

## Risks

- Five other hidden tasks already exist on this repo (slot 5/50) and the repo has ~2000 PRs; Scope Gate may find overlap with an older task on injections or highlighting.
- Run length: the reference solution is about 470 added lines (one new file plus edits in 3 source files and 3 existing test files); upstream tree-sitter-highlight's `intersect_ranges` is a known algorithm, so a strong agent may finish well under 500K. Local rollout must decide.
- The solution edits three existing engine test files (adds `(#set! injection.include-children)` to queries over a synthetic language whose content node has a single named child). Any implementation of the default rule must do the same, or those base tests fail; the description states the rule, so the change is implied, but a reviewer may flag a solution that edits tests.
- "Named children" (not all children) is a deliberate choice: this markdown grammar also gives `code_fence_content` anonymous `:`/`=` children, and excluding them would break `:=`. Upstream excludes all children; the description pins "named".
- Description is 344 words, slightly above the 330 target.
- Not covered and not specified: `injection.self`/`injection.parent`, reuse of a shifted-but-unchanged injection on `ParseIncremental` (left out to keep one purpose and the clause budget), token-source languages with several ranges (highlighted range by range).

## Platform
- Challenge ID: kh7d4eth7kzf5647659tb4wrn98kr7qr
- URL: https://shipd.ai/quests/olympus/challenges/kh7d4eth7kzf5647659tb4wrn98kr7qr
- Version (create 2026-12-10): kd706vdv74pre1rkvrtgbjqtfd8kszta
