Thêm vào package `analysis` một đồ thị module ES để Go analyzer biết một binding import trong file JavaScript, JSX, TypeScript hoặc TSX trỏ tới khai báo nào ở file khác. `BuildModuleGraph(files []*ParseResult) *ModuleGraph` dựng đồ thị từ các file đã parse và bỏ qua file thuộc ngôn ngữ khác. Mọi "biến" trả về là đúng con trỏ `*Variable` trong scope cấp module của file khai báo, tức `ScopeTree.GetScope(file.Ast)`.

`(*ModuleGraph).ResolveModule(from *ParseResult, specifier string) *ParseResult` chỉ xử lý specifier bắt đầu bằng `./` hoặc `../`, tính tương đối với thư mục của `from`, và lần lượt thử: đúng đường dẫn đó, rồi thêm đuôi `.ts`, `.tsx`, `.js`, `.jsx` theo thứ tự này, rồi `index` với bốn đuôi đó (cùng thứ tự) bên trong thư mục đó. Chỉ file có trong đồ thị mới được tính. Specifier khác (bare, tuyệt đối), không tìm thấy file, hoặc `from` không thuộc đồ thị thì trả về nil.

`(*ModuleGraph).ResolveExport(file *ParseResult, name string) (*ParseResult, *Variable)` trả về file và biến mà export `name` của `file` rốt cuộc trỏ tới.

Export cục bộ gồm khai báo được export (const/let/var kể cả destructuring, function, class) và `export { a as b }`, trong đó chỉ tên `b` được export. `export default x` với `x` là identifier, cũng như `export default function f() {}` và `export default class C {}`, cho export `default` trỏ tới binding đó, và `f`, `C` không được export dưới tên riêng.

Với default export ẩn danh (hàm, arrow, class không tên, hay biểu thức bất kỳ), kết quả là một biến tên `default` có `DeclNode` là chính node biểu thức được export, `Kind` là `VarKindFunction` cho hàm và arrow, `VarKindClass` cho class, `VarKindVariable` cho trường hợp còn lại, và lần gọi nào cũng trả về cùng một biến. Tên import/export viết bằng chuỗi (`export { a as "x y" }`) được dùng theo giá trị chuỗi.

Re-export đi theo ngữ nghĩa module ECMAScript. `export { a as b } from '...'` (kể cả `default`) tiếp tục tìm `a` trong module nguồn. Export một binding vốn được import thì đi tiếp tới nơi nó được khai báo. `export * as ns from '...'` và việc export lại một namespace import cho kết quả là module đó kèm biến nil.

`export * from '...'` chuyển tiếp mọi tên trừ `default`. Export cục bộ và re-export có tên luôn được ưu tiên hơn `export *`. Nếu một tên đến từ nhiều `export *` mà trỏ tới các binding khác nhau thì tên đó mơ hồ và không resolve được; nếu cùng một binding thì vẫn resolve bình thường.

Vòng tròn re-export, module nguồn không resolve được trong re-export có tên, tên không được export, tên được export nhưng module không khai báo, và file không thuộc đồ thị đều cho (nil, nil). Vòng tròn chỉ cắt nhánh bị lặp: tên tìm được ở nơi khác qua `export *` vẫn resolve; nguồn không resolve được của `export *` thì bị bỏ qua. Không trường hợp nào được panic hay lặp vô hạn.

`(*ModuleGraph).ResolveImport(file *ParseResult, v *Variable) (*ParseResult, *Variable)` resolve một binding import cấp module của `file`: default import tương ứng export `default`, named import (kể cả `default as x`) tương ứng tên được import, namespace import trả về module được import kèm biến nil. Nếu `v` không phải binding import của `file` hoặc không resolve được thì trả về (nil, nil). Để làm được điều đó, `import * as ns from '...'` giờ khai báo `ns` trong scope module với `Kind` là `VarKindImport`, và các tham chiếu tới `ns` được ghi vào `Refs`.

Cuối cùng, thêm trường `Modules *ModuleGraph` vào `Pass`. Khi `RunAnalyzers` chạy analyzer có `Language` là `LangJs`, `LangTs` hoặc `LangTsx`, trường này là một đồ thị duy nhất dựng từ mọi file JS, JSX, TS và TSX mà lần chạy đã parse, bất kể analyzer nhắm vào ngôn ngữ nào trong số đó; với analyzer của ngôn ngữ khác thì nó là nil.
