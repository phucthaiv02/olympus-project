# Runtime errors should say where they happened

When a GoAWK program fails at runtime, the only thing printed is the bare message. In a script of a few hundred lines spread over several `-f` files, `division by zero` or `NF set to negative value: -1` gives no hint which statement failed, or which call chain led there. Parse errors already print `file:line:col: message` (using `parseutil.FileReader` to map the line back to the right `-f` file), so users expect the same for runtime errors.

## Example

```
$ goawk 'function f(x){return 1/x} BEGIN{f(0)}'
division by zero
```

Expected:

```
<cmdline>:1:15: division by zero
f called from <cmdline>:1:33
```

## Proposal

- Every error raised while a statement or a pattern executes records the line/column where that statement or pattern starts (innermost statement; the condition of `if`/`while`/`do` and the whole `for` header count as the loop/if statement; both halves of a range pattern use the pattern start), plus the chain of user-defined function calls (callee name and the position of the call), innermost first.
- This covers every runtime error: arithmetic, field/`NF`/special variable assignment, I/O and redirection, `printf`/`sprintf` formats, errors returned by native Go functions, the call-depth limit.
- Errors raised outside statements (opening/reading input files, invalid `-v`/`Config.Vars`/`name=value` operands) carry no position.
- API: `interp.Error` keeps its `Error()` text and gains exported `Position lexer.Position` and `Frames []interp.Frame` (`Frame{Function string; Position lexer.Position}`); native function errors are wrapped in `*interp.Error` but stay reachable with `errors.Is`/`errors.As`.
- CLI: `file:line:col: message`, then one `name called from file:line:col` line per frame, with lines mapped back to the right `-f` file.

The `Action` AST node has no position today, and the VM only knows instruction offsets, so this needs positions to flow from the parser through the compiler (an offset → position table per code block) to the VM, without slowing down the instruction loop.

(Written locally for this task; not posted to GitHub.)
