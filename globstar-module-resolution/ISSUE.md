# Go checkers cannot follow an ES module import to the declaration it refers to in another file

Repo: DeepSourceCorp/globstar @ a43bacd721dc9b822f5bc9b63f878fadf5e397fd

## What I'm trying to do

I'm writing a Go checker for a TypeScript/JavaScript monorepo: "warn when a function exported from `src/legacy/**` is called anywhere else". The README, `docs/introduction.md:11` and `docs/supported-languages.md:36` say the Go interface offers "imports resolution, scopes, cross-file references", and `docs/reference/checker-go.md:83` says `Pass.Files` holds "all parse results for all files in the analysis (for multi-file analysis)". So in `app.tsx`:

```ts
import { run as go } from './legacy'      // ./legacy/index.ts
import * as L from './legacy/tasks'
go(); L.cleanup()
```

I expected to be able to ask the framework "which file and which declaration does `go` (or `L`) refer to?". There is no such API, and I cannot build one reliably on top of what the scope tree gives me:

1. `Pass.Files` only contains files of the analyzer's own `Language` (`analysis/analyzer.go:155,179`). A `LangJs` analyzer running on `a.js` sees `[a.js]` only; `util.ts` / `c.tsx` in the same folder are invisible, although JS, TS and TSX import each other freely.
2. The scope tree loses the information an import/export needs:
   - `import * as ns from './a'` declares nothing (`ns` is not in any scope);
   - imported variables do not record the module specifier or the imported name (`import { a as b }` gives a variable `b` with no link to `a` or `'./a'`);
   - `export { foo as bar }` only sets `foo.Exported = true`; the public name `bar` is lost;
   - `export { y as z } from './y'`, `export * from './x'`, `export * as ns from './x'` are ignored entirely;
   - `export default q` vs `export default function foo(){}` are indistinguishable from named exports.

Reproduction (go test in package `analysis`): for `function foo(){}\nexport { foo as bar }` the root scope has only `foo exported=true`; for `import * as ns from './a'\nns.foo()` it has no variables; for `export * from './x'\nexport { y as z } from './y'` it has no variables and nothing records the re-exports. A `LangJs` analyzer over a dir with `a.js`, `util.ts`, `c.tsx` sees `Files: [a.js]`.

## Expected

A project-wide module graph for the JavaScript family (`.js/.jsx`, `.ts`, `.tsx` together), available to Go analyzers, that:

- resolves a relative import specifier (`./x`, `../x`) from the importing file to a parsed file in the analysis: exact path first, then the path with a JS-family extension appended, then `index.<ext>` inside a directory of that name; bare specifiers (`react`, `node:fs`) resolve to nothing;
- for an imported local binding, returns the file and the `*Variable` of the declaration it ultimately refers to, following re-export chains the way ECMAScript's `ResolveExport` does: named re-exports with renaming, `export *` (which never forwards `default`, and where a name provided by two different star sources is ambiguous and resolves to nothing), `export * as ns`, default exports of a declaration or of a local identifier; cycles terminate and resolve to nothing;
- for a namespace import (`import * as L`), resolves to the target module.

Unresolvable imports (missing file, missing export, ambiguity, cycle) must return nil rather than panic.

## Why this follows from the project

- `docs/supported-languages.md:36`, `docs/contributing.md:19`, `docs/index.md:45`, `docs/introduction.md:11`, the roadmap ("Imports and Scope Resolution ... We currently have support for this in the Go interface for JavaScript") all advertise import resolution / cross-file references for JavaScript; `docs/guides/cross-file-analysis.md` and `docs/guides/scope-resolution.md` are empty.
- `Variable.Exported` and `VarKindImport` already exist (`analysis/scope.go`, `analysis/ts_scope.go:337-399`), i.e. the scope tree was designed to feed cross-file linking, but nothing consumes them.
- The cross-file tutorial on branch `cross-tutorials` (commit 0e9b065) tells checker authors to hand-roll `filepath.Join(FilePath, specifier)` and match it against `pass.Files`, which breaks on extensionless specifiers, index files, re-exports and JS/TS mixing.
