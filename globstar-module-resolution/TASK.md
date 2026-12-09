# Task: DeepSourceCorp/globstar — cross-file ES module import resolution

- Repo: https://github.com/DeepSourceCorp/globstar (MIT; Go)
- Commit: `a43bacd721dc9b822f5bc9b63f878fadf5e397fd`
- Issue URL: (để trống, issue tự viết trong `ISSUE.md`, không đăng GitHub)
- Slot (từ `slots.sh usable`, kiểm 2026-12-09): toàn platform 1/50, của mình 0/12. `slots.sh need DeepSourceCorp/globstar` không in repo (còn hạn).
- Title: Resolve ES module imports to their declarations across JavaScript and TypeScript files
- Ngôn ngữ: Go (go1.26.10, cgo tree-sitter). Category: Feature Request (task.json: `go`, `feature_request`)
- Challenge ID: (chưa tạo)
- Mode: A, Round 1. Ý tưởng 1 của vòng research globstar, người dùng chọn 2026-12-09.
- Description: viết tiếng Việt (`description_vi.md`) rồi **dịch tay** sang tiếng Anh (`description.md`) theo chỉ thị người dùng ngày 2026-12-09 (không dùng `make_description.py`). 636 từ tính cả title.

## Description (tiếng Anh)

Add an ES module graph to the `analysis` package so that Go analyzers can find which declaration in another file an import binding of a JavaScript, JSX, TypeScript or TSX file refers to. `BuildModuleGraph(files []*ParseResult) *ModuleGraph` builds the graph from parsed files and ignores files of other languages. Every variable returned is the exact `*Variable` pointer from the module-level scope of the declaring file, i.e. `ScopeTree.GetScope(file.Ast)`.

`(*ModuleGraph).ResolveModule(from *ParseResult, specifier string) *ParseResult` only handles specifiers that start with `./` or `../`, resolved relative to the directory of `from`, and tries in turn: that exact path, then that path with `.ts`, `.tsx`, `.js`, `.jsx` appended in this order, then `index` with those four extensions (same order) inside that directory. Only files in the graph count. Any other specifier (bare or absolute), a missing file, or a `from` that is not in the graph returns nil.

`(*ModuleGraph).ResolveExport(file *ParseResult, name string) (*ParseResult, *Variable)` returns the file and the variable that the export `name` of `file` ultimately refers to. Local exports are exported declarations (const/let/var including destructuring, function, class) and `export { a as b }`, where only the name `b` is exported. `export default x` with `x` an identifier, as well as `export default function f() {}` and `export default class C {}`, make the `default` export refer to that binding, and `f` and `C` are not exported under their own names. For an anonymous default export (a function, an arrow function, an unnamed class or any other expression), the result is a variable named `default` whose `DeclNode` is the exported expression node itself, whose `Kind` is `VarKindFunction` for functions and arrow functions, `VarKindClass` for classes and `VarKindVariable` otherwise, and the same variable is returned on every call. Import and export names written as strings (`export { a as "x y" }`) are used by their string value.

Re-exports follow ECMAScript module semantics. `export { a as b } from '...'` (including `default`) continues the lookup of `a` in the source module. Exporting a binding that was itself imported continues to where it is declared. `export * as ns from '...'` and re-exporting a namespace import resolve to that module with a nil variable. `export * from '...'` forwards every name except `default`. Local exports and named re-exports always take precedence over `export *`. If a name comes from several `export *` sources that refer to different bindings, the name is ambiguous and does not resolve; if they refer to the same binding it resolves normally. Circular re-exports, an unresolvable source module in a named re-export, names that are not exported, exported names that the module does not declare, and files that are not in the graph all give (nil, nil). A cycle only cuts the path that loops: names found elsewhere through `export *` still resolve, and unresolvable sources of `export *` are skipped. No case may panic or loop forever.

`(*ModuleGraph).ResolveImport(file *ParseResult, v *Variable) (*ParseResult, *Variable)` resolves a module-level import binding of `file`: a default import corresponds to the `default` export, a named import (including `default as x`) to the imported name, and a namespace import returns the imported module with a nil variable. If `v` is not an import binding of `file` or cannot be resolved, it returns (nil, nil). To make this possible, `import * as ns from '...'` now declares `ns` in the module scope with `Kind` `VarKindImport`, and references to `ns` are recorded in its `Refs`.

Finally, add a `Modules *ModuleGraph` field to `Pass`. When `RunAnalyzers` runs an analyzer whose `Language` is `LangJs`, `LangTs` or `LangTsx`, this field is a single graph built from every JS, JSX, TS and TSX file that the run parsed, regardless of which of these languages the analyzer targets; for analyzers of other languages it is nil.

## Kiểm tra trùng (2026-12-09)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `cross-file`, `ResolveImport`, `ModuleGraph`/`module resolution`, `namespace_import`, `re-export`/`export * from` (`code_check.sh`) | không có API/link cross-file; chỉ có `Variable.Exported` (không ai dùng) và docs quảng cáo tính năng | `analysis/ts_scope.go:337-399`; `analysis/analyzer.go:123,155,179` (Pass theo từng Language); docs `supported-languages.md:36`, `introduction.md:11`, `contributing.md:19`; `docs/guides/cross-file-analysis.md`, `scope-resolution.md` rỗng |
| 2 | từng bị gỡ | `git log -S` các từ khóa trên | không có commit thêm/gỡ; 0e9b065 (branch `cross-tutorials`, chưa merge) chỉ là tutorial bảo tự `filepath.Join` trong checker | `git show 0e9b065` |
| 3 | PR theo từ khóa | `dup_search.sh` "cross-file", "import resolution", "module resolution", "re-export", "scope resolution" | không PR nào làm; #206 (closed, docs), #64/#81 (checker) | 2026-12-09 |
| 4 | code PR khác | `pr_code_check.sh` (~200 PR, 29 chạm `analysis/scope.go`, `ts_scope.go`, `analyzer.go`, `language.go`, `pkg/analysis`) | #137 (CLOSED 2025-04-07) đồ thị phụ thuộc mức file cho incremental analysis (query chuỗi import), không link binding, không probe đuôi/index, không re-export; #235 (OPEN) sửa `Scope.AstNode` một dòng, không liên quan | `gh pr diff 137`, `gh pr view 235` |
| 5 | issue | dup_search | chỉ #216 (open, "call graph interface", 0 PR, không maintainer trả lời) — khác cơ chế | `issue_check.sh show 216` |
| 6 | quyết định thiết kế | Discussions (rỗng), roadmap, contributing | roadmap và `contributing.md:19` mời mở rộng import/scope resolution và cross-file | `docs/roadmap.md` |
| 7 | hệ sinh thái / fork | 54 fork; 14 fork push sau 2025-07 so `compare` | tất cả ahead_by=0 trừ c4nzin/globstarr (chỉ checker YAML TS); `gh search code TsScopeBuilder` chỉ có upstream | 2026-12-09 |
| 8 | project này | `grep -ril globstar */TASK.md */*/TASK.md` | không có task khác trên repo | rỗng |

## Tái hiện chỗ thiếu (go test trong Docker, 2026-12-09)

- Analyzer `LangJs` chạy trên thư mục có `a.js`, `util.ts`, `c.tsx` chỉ thấy `Files: [a.js]`.
- `import * as ns from './a'` không khai báo biến nào; `export { foo as bar }` chỉ đặt `foo.Exported=true`, mất tên `bar`; `export * from`, `export {y as z} from` không để lại gì; `export default function foo(){}` không phân biệt với export có tên.

## Các tầng phải sửa

- `analysis/ts_scope.go`: khai báo namespace import; tên trong `export {..} from` / `export * as` không phải tham chiếu cục bộ.
- Mới `analysis/modules.go`: bảng import/export từng file (default/named/namespace, alias, chuỗi, default ẩn danh, destructuring), resolver specifier (đúng tên → `.ts,.tsx,.js,.jsx` → `index.*`), linker kiểu ECMAScript ResolveExport (re-export, `export *` không chuyển `default`, mơ hồ, vòng tròn).
- `analysis/analyzer.go`: `Pass.Modules`, một đồ thị chung cho JS/TS/TSX.

## Hành vi test phủ (analysis/module_graph_test.go, 26 test)

- ResolveModule: đúng tên, thứ tự đuôi, index, `../`, bare/tuyệt đối/thiếu/không phải JS → nil, chéo ngôn ngữ.
- Export cục bộ: const/let/var/destructuring/function/class; `export {a as b}`; tên chưa khai báo → nil.
- Tên dạng chuỗi trong import/export/re-export.
- Default: khai báo có tên, identifier, `export {x as default}`; default ẩn danh (Name/Kind/DeclNode/cùng con trỏ).
- Re-export có tên (chuỗi nhiều tầng, `default`), `export *` (không `default`), `export * as ns`, ưu tiên cục bộ/có tên hơn star, mơ hồ, cùng binding qua nhiều nhánh, vòng tròn (có tên, tự trỏ, star lặp), nguồn không resolve.
- Export binding được import (có tên, default, namespace).
- ResolveImport: default, named, `default as`, namespace, `d, * as ns`, không resolve, biến không phải import, file ngoài đồ thị.
- Namespace import được khai báo trong scope, đếm Refs.
- `Pass.Modules` qua `RunAnalyzers`: JS analyzer resolve sang `.ts`/`index.tsx`, analyzer Python nhận nil, analyzer TS thấy file `.js`.

## Mệnh đề yêu cầu (13)

1. `BuildModuleGraph` bỏ qua file ngoài JS/JSX/TS/TSX; biến trả về là con trỏ trong `ScopeTree.GetScope(file.Ast)`.
2. ResolveModule: chỉ `./`, `../`; thứ tự probe; chỉ file trong đồ thị; còn lại nil.
3. ResolveExport trả về file + biến cuối cùng.
4. Export cục bộ (khai báo, destructuring, `export {a as b}` chỉ export `b`).
5. Default có tên / identifier; `f`, `C` không export dưới tên riêng.
6. Default ẩn danh: biến `default`, DeclNode, Kind, cùng con trỏ.
7. Tên dạng chuỗi.
8. Re-export có tên (kể cả default) và binding được import đi tiếp; namespace → (module, nil).
9. `export *` không chuyển `default`; cục bộ/có tên ưu tiên hơn star.
10. Mơ hồ → nil; cùng binding → resolve.
11. Vòng tròn/không resolve/không export/file ngoài đồ thị → (nil,nil); vòng chỉ cắt nhánh lặp; nguồn star hỏng bị bỏ qua; không panic.
12. ResolveImport (default/named/namespace; không phải import → nil); namespace import được khai báo, Refs.
13. `Pass.Modules` cho LangJs/LangTs/LangTsx, một đồ thị trên mọi file JS-family; ngôn ngữ khác nil.

## Rủi ro

- Scope Gate có thể đếm các dạng export là nhiều requirement (13 mệnh đề, 636 từ).
- Độ dài run: ước lượng 250–450K, có thể dưới 500K (repo nhỏ, ~3K dòng `analysis/`); chưa rollout.
- Default `export default x` resolve tới binding `x` (không phải binding `*default*` theo spec): đã nói rõ trong description.
- PR #235 mở sửa `buildScopeTree` (cùng file `scope.go`, solution không đụng file này).
