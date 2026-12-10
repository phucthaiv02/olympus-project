# grep: rewrite nested matches inside-out instead of discarding them

I use `grep.Replace` (and `gotreesitter grep -r`) to migrate call chains. Whenever one match sits inside another, only the outermost one is rewritten; the inner one is dropped with an `overlapping match discarded` diagnostic, so I have to run the same rewrite again and again until nothing changes, and even that gives the wrong result when the template repeats a metavariable.

## Example

Rust, pattern `$E.unwrap()`, template `$E?`:

```rust
fn f() { a.unwrap().unwrap(); }
```

Current: `fn f() { a.unwrap()?; }` plus `overlapping match discarded [9:19]`.
Expected: `fn f() { a??; }`.

Go, pattern `$E.Unwrap()`, template `must($E)`:

```go
_ = f(a.Unwrap(), b.Unwrap()).Unwrap()
```

Current: `must(f(a.Unwrap(), b.Unwrap()))` and two discarded matches.
Expected: `must(f(must(a), must(b)))`.

Go, pattern `$E.Twice()`, template `pair($E, $E)` on `a.Twice().Twice()`:
current `pair(a.Twice(), a.Twice())`, expected `pair(pair(a, a), pair(a, a))`. Re-running the command until nothing changes needs one run per nesting level, and never stops for a template whose output matches the pattern again, such as `$E.Unwrap()` → `$E.Unwrap().Unwrap()`.

`RunQuery` has the same problem, and also interacts with `where`:

```
find go::$E.Unwrap() where { not matches($E, "^b$") } replace { must($E) }
```

on `f(b.Unwrap(), c.Unwrap()).Unwrap()` gives `must(f(b.Unwrap(), c.Unwrap()))` today; expected `must(f(b.Unwrap(), must(c)))` (the `b` match fails `where` and stays, the `c` match passes and is rewritten inside the rewritten outer match).

## Why this is expected

- The package doc presents `Replace` as "rewrite every match of a pattern" (`$E.unwrap()` → `$E.expect("failed")` in `grep/doc.go`), and the match engine already returns the nested matches (`grep.Match` reports both `a.unwrap()` and `a.unwrap().unwrap()`); only the rewrite step throws the inner ones away.
- The only existing test for this case (`TestReplace_OverlapDetection`) just logs a note ("match engine may not return nested matches") and asserts nothing, so the discard looks like a placeholder rather than a design decision.
- Rewriting inner matches first and handing the rewritten text to the outer template is the only result that does not depend on how many times the user re-runs the command.

Expected behaviour in short: every match is rewritten once, inner first; a template's `$E` gets the code of `$E` after the matches inside it were rewritten (in every place `$E` appears); template output is not searched again; `Edits` holds one non-overlapping edit per outermost rewritten match so `ApplyEdits` gives the final code; no diagnostics for nesting; the parse-error check runs on the final code; with `where`, a failing match is left alone but its inner matches are still rewritten.
