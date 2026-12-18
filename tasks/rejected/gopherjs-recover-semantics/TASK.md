# Task: Make panic and recover in GopherJS behave the same as with gc (gopherjs/gopherjs)

- Repo: https://github.com/gopherjs/gopherjs (BSD-2-Clause, Go, ~13K stars)
- Commit: c70ca09561b7238dcd075e70118536113ab34acb (2026-12-16, "Merge pull request #1473 from Workiva/ac/math-trunc"). `git ls-remote` 2026-12-18: `HEAD` = `refs/heads/master` = SHA này (mới nhất). Mới hơn pin của `gopherjs-runtime-errors` (c60e599) 4 commit (#1468 nil array-pointer conversion, #1473 math.Trunc), không đụng phần panic/recover.
- Issue URL: (trống; issue viết cục bộ ở `ISSUE.md`, không đăng)
- Slot lúc chọn: all_used 4/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`: `gopherjs/gopherjs,2026-12-17,yes,BSD-2-Clause,4,50,0,12,`; `slots.sh need gopherjs/gopherjs` không in gì, tức còn hạn)
- Title: Make panic and recover in GopherJS behave the same as with gc
- Language: go — Category: bugfix
- Status: PILOT (stage 1). Không có test.patch / solution.patch. Next: rollout thử (`local-rollout`); chỉ viết test/solution nếu ≥ 250K.
- Ý tưởng chọn trong 5 ứng viên đã probe trong image: xem `ideation-report.md`.

## Description (English, `description.md`)

Nguồn tiếng Việt `description_vi.md` (= `desc-vi/description.vi.md`). **Bản tiếng Anh dịch tay, không qua gtx**: 2026-12-18 02:10–02:45 endpoint gtx trả HTTP 429 cho `make_description.py` (urllib) trong >15 lần thử, và trang "Sorry..." của Google cho mọi query có dấu tiếng Việt qua curl (log `dup/make_description.log`); câu ngắn ASCII vẫn 200, tức IP bị chặn tạm (nhiều agent dịch cùng lúc). Bản tay dịch sát từng câu tiếng Việt, giữ giọng báo bug, không thêm ý. Gate `make_description.py description.md --no-translate`: 308 từ (320 kèm title), ~13 câu, không flag nào. Khi gtx mở lại nên dịch lại bằng gtx để giữ quy trình (TPQ từng FAIL `ai_generated` với bản người viết kiểu spec). Khuôn int128 / runtime-errors: câu yêu cầu + một ví dụ (không có output đầy đủ cho mọi ngữ cảnh), một bất biến rộng (quy tắc recover của spec) + danh sách ngữ cảnh ở mức nhóm, oracle ngoài (`go run`), không có đoạn loại trừ (quy tắc "Không loại trừ sớm").

Nội dung `description.md`:

> Please fix GopherJS so that `panic` and `recover` give the same results as when the program is built with gc. My program uses `defer` and `recover()` to stop panics and keep running, but with GopherJS there are places where `recover()` returns nil while gc gets the panic back, and places where it is the other way around. For example, `T` has a method `Rec` with a value receiver that calls `recover()`. With `var i I = T{}`, the statement `defer i.Rec()` placed before a `panic` stops the panic when the program runs with gc, but does not stop it when the program runs with GopherJS.
>
> The Go rule must hold everywhere. While a panic is in progress, `recover()` returns the panic value when it is called directly in the function that the deferred call runs. This does not depend on how that deferred call is written. It can be a plain function, a closure, a variable of function type, a method called through a value, a pointer or an interface, a method promoted from an embedded field, a method value, a method expression, a method of a generic type, or a function made with `reflect.MakeFunc`. If `recover()` is called from a function further down, or if `recover` itself is deferred, the panic is not stopped, just like with gc.
>
> When a deferred function panics while another panic is in progress, the new panic replaces the old one. If `recover()` gets the newest panic, the program continues normally, just like with gc. This must also hold when several panics follow one another, when the deferred function blocks (for example waiting on a channel or printing output), when `runtime.Goexit` is used, and in goroutines.
>
> The program must print exactly what it prints when run with `go run`, including after a panic has been stopped in a calling function further up.

## Hành vi hiện tại đã chạy (image của task, `probes/`, mỗi thư mục một chương trình; `probes/run.sh` chạy `go run` và `gopherjs run` rồi diff; output trong `probes/out/`)

| Ngữ cảnh | Probe | gc (go1.21.13) | GopherJS @ c70ca09 | Code liên quan (đã mở đọc) |
|---|---|---|---|---|
| method receiver giá trị gọi qua interface, `defer i.Rec()` | `rc_ifacevalue` | recover được | nil, panic thoát lên caller | proxy method `compiler/functions.go:176-190` (struct: primary trên ptr prototype, proxy `this.$val`), lời gọi interface |
| method promote từ field nhúng giá trị, qua interface | `rc_embvi` | recover được | nil | wrapper promoted method `compiler/prelude/types.js:286-300` (`target.prototype[m.prop] = function(...args)`) |
| method của kiểu generic qua interface | `rc_geniface` | recover được | nil | method của instance generic (`compiler/functions.go`, `compiler/internal/typeparams`) |
| method value lấy từ interface `f := i.Rec; defer f()` | `rc_mvi` | recover được | nil | `$methodVal` `compiler/prelude/prelude.js:218-231`, `compiler/expressions.go:625` |
| method expression `defer T.Rec(T{})` | `rc_mexpr` | recover được | nil | `$methodExpr` `prelude.js:233-249` (đã có `$stackDepthOffset--`), `expressions.go:629-631` |
| `reflect.MakeFunc` rồi defer | `rc_makefunc` | recover được | nil, rồi crash `JavaScript error: Cannot read properties of undefined (reading '0')` ở `$callDeferred` | `compiler/natives/src/reflect/reflect.go:355-370` (`js.MakeFunc`), `compiler/prelude/jsmapping.js` |
| `defer recover()` | `rc_deferdirect` | không chặn (panic thoát) | chặn | wrapper của defer builtin `compiler/expressions.go:905` `delegatedCall` (issue #1127, PR #1222 mở) |
| deferred panic thay panic cũ, recover panic mới | `rc_double` | chạy tiếp bình thường | panic cũ `first` vẫn thoát | `$callDeferred`/`$panic` `compiler/prelude/goroutines.js:10-119`, `panicStack` (issue #1126) |
| ba panic nối tiếp | `rc_triple` | chạy tiếp | `second` thoát, rồi crash uncaught `Error: first` | như trên |
| `defer panic("x")` builtin thay panic cũ | `rd_deferpanic` | chạy tiếp | panic cũ thoát | `delegatedCall` + `panicStack` |
| method promote từ **interface nhúng** trong struct | `rd_embiface` | recover được | nil | wrapper promoted qua field interface |
| double panic khi hàm deferred block | `rd_blockdouble` | chạy tiếp | `first` thoát | resume `$blk` + `panicStack` |
| double panic trong goroutine | `rd_goroutinedouble` | chạy tiếp | crash uncaught `Error: g1` | `$go` + `$callDeferred` |
| đã giống gc (phải giữ) | `rc_pmexpr`, `rc_embptr`, `rc_reflectcall`, `rc_reflectmethod` (gc **không** recover qua `reflect.Value.Call`), `rc_goexitpanic`, `rc_goexitrecover`, `rc_handlerpanic`, `rc_blockescape*`, `rc_panicnilrec`, `rc_deferloopgen`, `rd_genmv`, `rd_namedfunc`, `rd_namedint`, `rd_ptrvaluemethod`, `rd_returnedclosure`, `rd_valuemethodvalue`, `rd_withargs`; `rec2` (helper sâu hơn → nil, nested defer, deep stack 30 frame, blocking defer) | | | |

Cơ chế hiện tại: `$recover` (`goroutines.js:120-126`) so độ sâu stack JS (`new Error().stack.split("\n").length` + `$stackDepthOffset`) với độ sâu lúc `$callDeferred` bắt đầu chạy defer, chấp nhận đúng chênh lệch 2. Mọi frame JS phụ (proxy, wrapper, bind, MakeFunc) làm lệch độ sâu; một số wrapper (`$methodExpr`, `$ifaceMethodExpr`) bù bằng `$stackDepthOffset--`, các wrapper khác thì không.

## Kiểm trùng (2026-12-18)

| # | Kiểm tra | Từ khoá / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code trong repo | `code_check.sh` `\$recover`, `stackDepthOffset`, `getStackDepth`, `panicStack`, `methodExpr`, `makeFunc` (`dup/code_check.txt`) | chưa làm; cơ chế stack-depth từ 2014 | `goroutines.js:1-8,120-126`, `prelude.js:237,256`; commit 48b32e4a (2014) "improved go$getStackDepth" |
| 2 | bị gỡ có chủ đích | như trên | không | không có commit gỡ/revert liên quan |
| 3 | PR theo từ khoá | `dup_search.sh` 10 cụm: recover, recover nil, double panic, defer recover, stackDepth, MakeFunc recover, panic wrapper, deferred method, Goexit, callDeferred (`dup/dup_search.txt`) | **RISK**: PR #1222 OPEN (2023-07-28) "Decrement $stackDepthOffset in deferred wrapper func" — 1 dòng trong `delegatedCall`, chỉ sửa `defer recover()` (#1127); nhánh `origin/fix1127` = cùng commit f81b87cb. Các PR khác đã merge và cũ (#1084, #1031, #1037 sửa unwinding/blocking defer 2021) | `gh pr view 1222`; `git show f81b87cb` |
| 4 | code của PR khác | `pr_code_check.sh --limit 300 --grep stackDepth --grep panicStack --grep '\$recover'` trên `compiler/prelude/goroutines.js compiler/prelude/prelude.js compiler/natives/src/reflect` (`dup/pr_code_check.txt`) | không PR nào thêm dòng chứa các định danh này; PR mở đụng các file: #1469 (globalThis), #1472 (pointer type trong composite literal) — không liên quan | `dup/pr_code_check.txt` |
| 5 | issue tương tự | `issue_check.sh show` #1127, #1126 | cả hai OPEN, nhãn bug, do maintainer (nevkontakte) mở; #1127 có PR #1222 tham chiếu; #1126 không có PR. #1083, #780, #381, #1030 đã đóng (đã sửa, các trường hợp blocking/unwinding khác) | output `issue_check.sh` (ghi trong CHECK-LOG) |
| 6 | quyết định thiết kế | `doc/compatibility.md` mục "Known Go specification violations", known-fail `tests/gorepo/run.go` | không bác: compatibility.md chỉ liệt kê negative shift; known-fail chỉ có `fixedbugs/issue43942.go` → #1126 (category other) | `tests/gorepo/run.go:151` |
| 7 | hệ sinh thái / fork | nhánh của repo (`git branch -r`): `fix1127` (2 commit, = PR #1222), `go1.22` (Grant Nelson, 7 ahead, reflectlite), `generics` (cũ) | không có nhánh làm lại cơ chế recover | `git log master..origin/fix1127` |
| 8 | project này | `gopherjs-pointer-conversions`, `gopherjs-evaluation-order`, `gopherjs-runtime-errors` | khác hành vi: chuyển đổi con trỏ; thứ tự đánh giá; nội dung/giá trị lỗi runtime (runtime-errors có mục "method value from nil interface" và dùng `recover()` để đọc lỗi, nhưng không đổi *khi nào* recover lấy được panic). Chồng file: `goroutines.js` (runtime-errors sửa `$close/$send`), `expressions.go` | các `description.md`, `gopherjs-runtime-errors/TASK.md` |

## Các tầng phải sửa (file đã mở đọc)

1. Prelude runtime panic/defer: `compiler/prelude/goroutines.js` (`$callDeferred`, `$panic`, `$recover`, `panicStack`, `$getStackDepth`): cách xác định "được gọi trực tiếp bởi hàm deferred" và chuỗi panic thay thế nhau, kể cả khi hàm deferred block và được resume.
2. Wrapper sinh bởi compiler: `compiler/functions.go:158-200` (proxy method cho receiver giá trị/con trỏ, kiểu wrapped), `compiler/expressions.go:905` (`delegatedCall` cho defer builtin/có tham số), `expressions.go:620-635` (method value, method expression), cách emit `recover()` (`expressions.go:1093`) và khung hàm có defer (`functions.go:323-339`).
3. Wrapper trong prelude: `compiler/prelude/prelude.js` (`$methodVal`, `$methodExpr`, `$ifaceMethodExpr`), `compiler/prelude/types.js:286-300` (promoted method qua field nhúng), `jsmapping.js` (hàm JS bọc hàm Go).
4. Natives: `compiler/natives/src/reflect/reflect.go:355` (`MakeFunc` phải trong suốt) và `Value.Call` (phải **không** trong suốt), `compiler/natives/src/runtime` (`Goexit`).
5. Generic: method của instance (`compiler/internal/typeparams`, emit qua `functions.go`).

Mẫu có sẵn để chép: chỉ có mẹo `$stackDepthOffset--` ở `$methodExpr`/`$ifaceMethodExpr` (G1 RISK thấp: chỉ là bù độ sâu cho một wrapper, không có cơ chế chung); không có phần nào của gc chép được (gc dùng frame pointer/argp của runtime, `runtime/panic.go`, khác hẳn).

## Cổng G1–G15

| # | Kết luận | Bằng chứng |
|---|---|---|
| G1 mẫu trong repo | RISK (thấp) | mẹo `$stackDepthOffset--` ở `prelude.js:237,256` gợi ý cách bù cho wrapper; nhưng không cho biết wrapper nào tồn tại và không sửa được chuỗi panic |
| G2 port từ tham chiếu | PASS | gc làm bằng `argp`/frame trong `runtime/panic.go` (không áp dụng cho JS); test `test/recover*.go` trong GOROOT là ví dụ hành vi, không phải cài đặt |
| G3 PR/nhánh làm cùng | RISK | PR #1222 (mở từ 2023, 1 dòng) chỉ phủ ngữ cảnh `defer recover()`; không PR/nhánh nào cho 8 ngữ cảnh còn lại. Scope Gate có thể tính phần chồng ~1 dòng |
| G4 all_used > 0 | RISK | 4/50 bài ẩn; #1126/#1127 là issue mở của maintainer nên có thể có bài ẩn nhắm vào. Không phải "chỗ thiếu hiển nhiên nhất" (compatibility.md chỉ nêu negative shift; embed/unsafe.Add/go1.22 mới là gap được liệt kê) |
| G5 obvious gap / test suite chính thức | RISK | `test/recover*.go` của Go có sẵn trong GOROOT image (đều đang pass hoặc skip trên GopherJS nên không chỉ ra chỗ hỏng) |
| G6 ≥ 3 tầng | PASS | prelude runtime (goroutines.js), wrapper của compiler (functions.go, expressions.go), wrapper prelude (prelude.js, types.js, jsmapping.js), natives (reflect, runtime) |
| G7 phạm vi hành vi | PASS | một quy tắc (recover chỉ chặn khi gọi trực tiếp trong hàm deferred, panic mới thay panic cũ) + danh sách ngữ cảnh nhóm; 308 từ, ~13 mệnh đề |
| G8 repo nổi tiếng | RISK (thấp) | ~13K stars nhưng 4/50 |
| G9 thư viện nền làm sẵn | PASS | node không có khái niệm panic/defer của Go |
| G10 lần thử đầu sai | PASS (dự đoán, chưa đo) | Bản đầu hợp lý: (a) thêm `$stackDepthOffset--` vào `delegatedCall` (như PR #1222) và vào proxy method → sửa `rc_deferdirect`/`rc_ifacevalue` nhưng promoted wrapper (`types.js`), `$methodVal`, MakeFunc, generic vẫn sai — chỉ lộ khi chạy từng ngữ cảnh; (b) nới điều kiện `$recover` (chấp nhận chênh 2 hoặc 3) → làm hỏng ngữ cảnh "helper sâu hơn" (`rec2` helper, phải trả nil) và `reflect.Value.Call` (gc không recover) — chỉ lộ khi so với gc; (c) thay bằng đánh dấu frame tường minh → mọi wrapper và đường resume của hàm deferred block (`$blk`, `goroutines.js:70-75`) phải chuyển dấu, sai ở chỗ nào chỉ thấy khi chạy; (d) panic thay thế: pop/push `panicStack` sai thứ tự → `rc_double` qua nhưng `rc_triple`, block+double, goroutine double, Goexit+panic sai; (e) crash JS sau khi panic thoát qua MakeFunc là trạng thái `deferStack` hỏng, chỉ thấy khi chạy tiếp chương trình |
| G11 một chiều hay phối hợp | PASS | wrapper (compiler/prelude/natives) và `$recover` phải thống nhất một quy ước nhận diện frame; chuỗi panic là trạng thái chung giữa `$panic`, `$callDeferred`, resume của goroutine |
| G12 prechecks | n/a | chưa push (pilot) |
| G13 ≥ 6 ngữ cảnh, không hook chung | PASS (có rủi ro) | 13/32 chương trình probe sai (9 ở lượt `rc_*`, 4 ở lượt `rd_*`), mỗi cái qua một đường code riêng: proxy method (`functions.go`), promoted wrapper (`types.js`), method value (`prelude.js $methodVal`), method expression (`$methodExpr` + emit), generic instance, MakeFunc (`natives/reflect` + `jsmapping.js`), `delegatedCall` (`expressions.go`), chuỗi panic (`goroutines.js`), crash trạng thái defer. Hook chung có thể có: `$recover`/`$callDeferred` — nhưng đổi chỉ ở đó không sửa được frame phụ của từng wrapper (rủi ro: agent tìm được cách nhận diện frame tổng quát) |
| G14 vòng thử đắt | PASS (vừa) | đo trong image cuối `olympus-task-gopherjs-recover-semantics:ef680c509d91` (container `--memory 1200m --cpus 2`, máy đang chạy rollout khác): sửa `goroutines.js` → `go install .` 10,9 s; `gopherjs run` chương trình probe sau khi build lại (biên dịch lại stdlib vì cache theo binary) 21,6 s; `go run` cùng chương trình 2,0 s → một vòng ≈ 35 s. (Image probe trước đó, cùng Dockerfile/commit: 9,1 s + 14,4 s.) `gopherjs test . --run 'TestBlockingInDefer|TestIssue1083|TestIssue780'` trong `tests/`: 15,7 s, PASS. Chậm hơn nhiều so với bramble/brython (vài giây/1 s), nhanh hơn llgo (phút) |
| G15 oracle ngoài | PASS | gc (`go run`, Go 1.21.13 trong image). Description chỉ đưa một ví dụ không kèm output; kết quả mọi ngữ cảnh khác chỉ biết bằng chạy gc |

## Hành vi test cần phủ (mỗi dòng một chương trình, so output với gc)

- `defer i.Rec()` với receiver giá trị qua interface: struct, kiểu số có tên, kiểu generic
- method promote qua field nhúng giá trị / con trỏ / interface nhúng, gọi trực tiếp và qua interface
- method value (`f := v.M`, `f := i.M`, `f := G[int]{}.M`) rồi `defer f()`
- method expression `T.M`, `(*T).M`, `I.M`
- `reflect.MakeFunc` deferred (recover được); `reflect.Value.Call`/`Method(i).Call` deferred (không recover được)
- `defer recover()`; recover trong hàm helper được hàm deferred gọi (nil)
- panic trong hàm deferred thay panic cũ: hai, ba panic; trong goroutine; khi hàm deferred block; với `runtime.Goexit`
- panic thoát lên caller rồi chương trình chạy tiếp (không crash, `deferStack` còn đúng)
- regression: `tests/` (deferblock, goroutine, misc), gorepo `recover*.go`, `fixedbugs/issue43942.go` bỏ khỏi known-fail

## Mệnh đề yêu cầu (~13)

1 panic/recover cho cùng kết quả như gc; 2 recover trả về giá trị panic khi gọi trực tiếp trong hàm deferred; 3 không phụ thuộc cách viết lời gọi deferred: hàm, closure, biến hàm; 4 method qua giá trị/con trỏ/interface; 5 method promote từ field nhúng; 6 method value, method expression; 7 method của kiểu generic; 8 `reflect.MakeFunc`; 9 recover từ hàm sâu hơn hoặc `defer recover()` không chặn; 10 panic mới thay panic cũ, recover panic mới thì chạy tiếp; 11 nhiều panic nối tiếp, hàm deferred block, `runtime.Goexit`, goroutine; 12 output giống `go run`; 13 kể cả sau khi panic được chặn ở hàm phía trên.

## Rủi ro

- Độ dài run chưa đo (dự đoán sai 12/12). Nguy cơ chính: agent tìm ra một cách nhận diện frame tổng quát (ví dụ đánh dấu hàm đích trước khi `$callDeferred` gọi, và `recover()` được compiler emit kèm định danh hàm) rồi chỉ còn vài wrapper phải xử lý → run ngắn như runtime-errors (142K). P3 ở mức vừa (~25–30 s/vòng).
- Scope Gate: PR #1222 trùng một ngữ cảnh (1 dòng); #1126/#1127 là issue mở của maintainer, bài ẩn có thể đã nhắm vào. Repo đã có 3 task trong project (evaluation-order từng bị "derivative 0.81").
- Fairness: mọi output đều deterministic (không in địa chỉ, không dùng output panic uncaught của gc vì có goroutine trace); test chỉ so stdout của chương trình có recover.
- `reflect.Value.Call` không trong suốt ở gc: đúng theo "giống go run" nhưng có thể bị coi là mâu thuẫn với "không phụ thuộc cách viết" — description không liệt kê nó trong danh sách trong suốt.
