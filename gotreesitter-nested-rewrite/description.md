Let `grep.Replace` rewrite matches inside another match, from the inside out, instead of just rewriting the outermost match.

For example, with Rust, pattern `$E.unwrap()` and template `$E?` on `a.unwrap().unwrap()` must produce `a??`. With Go, pattern `$E.Unwrap()` and template `must($E)` on `f(a.Unwrap(), b.Unwrap()).Unwrap()` must produce `must(f(must(a), must(b)))`. With three or four levels of nesting, the result must be right in the same way.

When a match's template uses `$E`, it receives the code of `$E` after every match inside it has been rewritten. If a template uses a metavariable twice, both places receive the rewritten version. For example, `$E.Twice()` with template `pair($E, $E)` on `a.Twice().Twice()` produces `pair(pair(a, a), pair(a, a))`. The code produced by the template is not searched for matches again. So the template `$E.Unwrap().Unwrap()` on `a.Unwrap()` only produces `a.Unwrap().Unwrap()`.

In the `Edits` of the result, each outermost rewritten match has exactly one edit. The edits do not overlap, and `ApplyEdits` with those edits produces the final code. `Diagnostics` has no entries for nested matches. The check for new parse errors is done on that final code.

`RunQuery` with `replace { ... }` does the same. The `where { ... }` condition is checked against the original code of each match. A match that does not pass `where` is not rewritten, but matches inside it are still rewritten if they pass. For example, with `where { not matches($E, "^b$") }` and `must($E)`, the code `f(b.Unwrap(), c.Unwrap()).Unwrap()` becomes `must(f(b.Unwrap(), must(c)))`. The `gotreesitter grep -r` command also rewrites by the same rules.
