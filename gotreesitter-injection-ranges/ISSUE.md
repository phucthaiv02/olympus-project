# Injected languages see the `> ` of a blockquote: honor tree-sitter injection ranges

An injection always covers the whole span of its `@injection.content` node as one contiguous range. tree-sitter (the CLI's `tree-sitter-highlight`, and Neovim) excludes the content node's children from the injected ranges by default, and supports the `injection.include-children` and `injection.combined` properties; neither exists here (`detectInjections` in internal/engine/injection.go builds `[]Range{contentNode.Range()}`, and the highlighter parses `source[start:end]` as a standalone document). `#offset!` on `@injection.content` is also ignored by both.

## Example

```markdown
> ```go
> x := 1
> y := 2
> ```
```

The markdown grammar parses this as `code_fence_content (block_continuation) (block_continuation)`: every `> ` is a child of the content node.

Current:
- `InjectionParser` reports one go injection `[10,28)` = `"x := 1\n> y := 2\n> "`; the Go tree is `(source_file (short_var_declaration ...) (ERROR) (short_var_declaration ...) (ERROR))`.
- `Highlighter` (built-in markdown configuration) colors each `>` as a Go `operator`.

Expected:
- Two ranges `[10,17)` and `[19,26)`, one Go tree spanning both, no errors.
- `> ` keeps markdown's `punctuation.special`.

The same happens with the indentation of a fence inside a list item.

## Also missing

- `(#set! injection.include-children)` to keep the old whole-node behaviour per pattern.
- `(#set! injection.combined)`: one tree for all matches of a pattern with the same language (e.g. a function split across two `<script>` elements, or several markdown fences forming one program).
- `#offset!` on `@injection.content`.
- The highlighter should clip injected highlights to the injected ranges (a Go raw string spanning two quoted lines must not color the `> ` between them), and should follow the injection configuration of the injected language (a `markdown` fence containing a `go` fence).

`InjectionParser.ParseIncremental` and `Highlighter.HighlightIncremental` should give the same result as a fresh parse / highlight.
