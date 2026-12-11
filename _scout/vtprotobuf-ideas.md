# vtprotobuf: ý tưởng task (scout 2026-12-11)

- Repo: https://github.com/planetscale/vtprotobuf (BSD-3-Clause, khoảng 1.1K sao, slot 3/50)
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/vtprotobuf`
- HEAD: `8ae5a48058dfef04b459e898e94ec5bc159b13c6` (2026-07-02, "Merge pull request #168 ...")
- Go 1.26.4 (go.mod), google.golang.org/protobuf v1.36.10, protoc dùng trong Makefile: 21.12 (`_vendor/protobuf-21.12`)
- Bản protobuf-go v1.36.10 để đọc oracle: `C:/Users/phuct/Desktop/olympus-project/_scout/protobuf-go`
- Diff PR #170 (editions + Opaque) đã tải: `C:/Users/phuct/Desktop/olympus-project/_scout/pr170.diff`
- Không chạy được code (host chặn `go test`, không dùng Docker): mọi hành vi hiện tại bên dưới là **đọc code, chưa kiểm**.

## Kết luận nhanh

**Repo hợp kém.** Các hướng hợp khuôn int128 nhất (editions, Opaque API, deterministic marshal, UTF-8 validation) đều đã có PR (mở hoặc đóng), nên rơi G3. Phần còn lại:

| Hạng | Ý tưởng | P1 | P2 | P3 | P4 | G1/G2/G9 | Trùng | Run dự đoán |
|---|---|---|---|---|---|---|---|---|
| 1 | Extensions proto2 chạy đúng ở mọi method sinh ra (kèm extension kiểu group, packed) | trung bình (6–7 ngữ cảnh, nhưng có thể gom vào một helper runtime) | mạnh (proto.Marshal/Equal/Clone/Unmarshal) | yếu–vừa (20–40 s/vòng) | có (≥ 5 chỗ) | **G9 yếu**: có đường tắt dùng chính thư viện protobuf-go | sạch (issue #62, #104 mở, không PR, không fork) | 150–300K |
| 2 | Group (DELIMITED) đúng ở mọi nơi: decode group, repeated group, group trong oneof | yếu | mạnh | yếu–vừa | có | **G1 rơi**: chép mẫu repeated message | sạch (issue #100 mở) | 80–150K |
| 3 | JSON codegen tương thích protojson (MarshalJSONVT/UnmarshalJSONVT) | vừa | mạnh (protojson) | yếu–vừa | mạnh | **G2 rủi ro cao**: protojson là cài đặt chuẩn đọc được trong module cache; có generator công khai làm việc này | issue #153 mở; fork ajheflin có stub, stackrox PR hackathon (đã đóng) | 300–600K nhưng dễ bị Scope Gate "publicly-solved" |

Nếu phải pilot, chọn **ý tưởng 1 gộp phần group-typed extension** (xem 1b), nhưng kỳ vọng thật lòng là dưới 500K. Khuyến nghị: **không ưu tiên repo này**; chỉ pilot nếu hết repo tốt hơn.

---

## Các hướng đã loại (kèm bằng chứng)

| Hướng | Lý do loại | Bằng chứng |
|---|---|---|
| Protobuf editions (field_presence, repeated_field_encoding, message_encoding, utf8_validation) | G3: 2 PR mở | PR #163 (2025-07, chỉ bật flag), PR #170 (2026-08-17, +7206 dòng, sửa clone/equal/marshal/pool/size/unmarshal, thêm `generator/layout.go`, test editions/hybrid/opaque). Fork flaticols cũng có editions + opaque |
| Opaque API / hybrid | G3: PR #170 | tiêu đề PR #170 "Support protobuf editions and the protoc-gen-go Opaque API" |
| Lazy fields (`[lazy = true]`, issue #150) | cần Opaque API (chưa có ở base), PR #170 chủ động từ chối lazy | pr170.diff dòng 84: "`[lazy = true]` is rejected" |
| Deterministic/stable marshal (issue #82) | G3: PR #133 mở | PR #133 "Support stable marshaling"; `marshalto.go` đã có cờ `Stable` chưa dùng |
| UTF-8 validation (issue #146) | G3: PR #161 (đã đóng, maintainer đòi opt-in flag); cũng là "điểm quyết định grep được" | PR #161, comment của mattrobenolt: "it would have to be done as a flag to opt into this behavior" |
| Closed enum proto2 (giá trị lạ phải vào unknown fields) | Không có oracle: protobuf-go coi mọi enum là open | `_scout/protobuf-go/internal/impl`: không có xử lý `IsClosed()` khi decode, chỉ `filedesc/desc.go:239` định nghĩa |
| Pool đệ quy / pool repeated (issue #162, #63, #144) | hành vi chỉ là hiệu năng, oracle phải đếm allocation; maintainer gắn "needs more info"; nhiều fork tự hack (19910211 "fix pool 列表情况下...", flaticols "Fix ResetVT to preserve byte slice capacity in oneof fields") | issue #63, #162, compare fork |
| Negative zero (issue #174) | bug một điểm, quá nhỏ | issue #174 |
| Size caching như `sizeCache` của protobuf-go | chỉ ảnh hưởng hiệu năng, không có oracle đúng/sai | — |

---

## Ý tưởng 1: Extensions proto2 phải đúng ở mọi method vtproto sinh ra

### Title kiểu issue
"MarshalVT/SizeVT/EqualVT/CloneVT drop extension fields, and UnmarshalVT wipes already-decoded fields when it meets an extension"

### Hành vi người dùng muốn
Với message có `extensions N to M;`, mọi method sinh ra phải xử lý extension giống protobuf-go:
- `SizeVT() == proto.Size(m)`; `MarshalVTStrict()` cho đúng byte như `proto.Marshal(m)` (protobuf-go ghi extension trước, sắp xếp tăng dần theo số, rồi tới field, rồi unknown); `MarshalVT()` round-trip được (`proto.Equal`).
- `UnmarshalVT` (và `UnmarshalVTUnsafe`) giải extension đã đăng ký trong `protoregistry.GlobalTypes` vào extension field, **merge** như proto.Unmarshal (message gặp hai lần thì merge, repeated thì nối, scalar thì lấy giá trị cuối), chấp nhận cả packed lẫn unpacked cho repeated scalar; extension chưa đăng ký thì vào unknown fields.
- `EqualVT == proto.Equal`, `CloneVT` sao chép sâu extension (sửa bản clone không ảnh hưởng bản gốc), `ResetVT` xoá extension.
- (Tuỳ chọn để chặn đường tắt) Giá trị extension kiểu message có method vtproto phải được mã hoá/giải mã bằng chính các method đó; `UnmarshalVTUnsafe` phải alias string/bytes của extension vào buffer đầu vào như với field thường.

### Ví dụ nhỏ
```proto
syntax = "proto2";
message M { optional int32 foo = 1; extensions 100 to max; }
extend M { optional int32 bar = 100; repeated sint64 baz = 101 [packed = true]; optional group G = 102 { optional string s = 1; } }
```
- `m := &M{Foo: proto.Int32(1)}; proto.SetExtension(m, E_Bar, int32(-2))`; `m.MarshalVT()` hiện tại: không có extension (issue #104 xác nhận, chưa kiểm local).
- Wire `08 01 a0 06 02` (foo=1 rồi bar=2) đưa vào `UnmarshalVT`: đọc code thì foo bị xoá. Lý do: `features/unmarshal/unmarshal.go:852` sinh `proto.UnmarshalOptions{AllowPartial: true}.Unmarshal(dAtA[iNdEx:iNdEx+skippy], m)`, không có `Merge: true`, mà `protobuf-go/proto/decode.go:94-95` gọi `Reset(m)` khi `!o.Merge`. Extension thứ hai cũng xoá extension thứ nhất. Chưa kiểm bằng chạy. Bug này không ai báo (issue #104 dùng proto.Marshal, vốn ghi extension trước nên không lộ).

### P1: ngữ cảnh
| # | Ngữ cảnh | File |
|---|---|---|
| 1 | SizeVT | `features/size/size.go` (hiện chỉ cộng `len(m.unknownFields)`, dòng 324) |
| 2 | MarshalToSizedBufferVT (ghi ngược) | `features/marshal/marshalto.go:593-610` |
| 3 | MarshalVTStrict (thứ tự theo số field) | cùng file, nhánh strict |
| 4 | UnmarshalVT / unmarshal_unique | `features/unmarshal/unmarshal.go:844-865` (sai Merge) |
| 5 | UnmarshalVTUnsafe (alias) | cùng file, nhánh unsafe |
| 6 | EqualVT / EqualMessageVT | `features/equal/equal.go:119` (chỉ so unknownFields) |
| 7 | CloneVT | `features/clone/clone.go:225` (chỉ copy unknownFields) |
| 8 | ResetVT / pool | `features/pool/pool.go` (gọi `m.Reset()` nên có lẽ đã đúng; chưa kiểm) |
| 9 | Helper runtime mã hoá giá trị extension theo kind lúc chạy | `protohelpers/protohelpers.go` (mới) |

Có hook chung: kiểu extension chỉ biết lúc chạy (extension có thể khai báo ở package khác), nên lời giải tự nhiên là **một helper runtime** trong `protohelpers` (switch theo `xt.TypeDescriptor().Kind()`), còn mỗi generator chỉ sinh một lời gọi. P1 vì vậy chỉ ở mức trung bình: 6–7 file phải sửa, nhưng phần logic nằm gần hết ở một chỗ.

### P2: oracle
`google.golang.org/protobuf` (proto.Marshal/Size/Equal/Clone/Unmarshal, protoregistry). Đọc `internal/impl/encode.go:157-163` (extension ghi trước field) và `:266-310` (sắp xếp số extension khi có ≥ 2). Docker: base `olympus-base-go`, `apt-get install protobuf-compiler` (Debian bookworm/trixie có 3.21.12, khớp Makefile), `go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10`, `go mod download`. Offline, tất định (extension được sắp xếp nên so byte được với MarshalVTStrict).

### P3: vòng thử
Sửa generator → `go install ./cmd/protoc-gen-go-vtproto` (5–15 s khi đã có cache) → `protoc` sinh lại testproto (< 1 s) → `go test ./testproto/...` (biên dịch code sinh ra, 10–20 s). Khoảng 20–40 s/vòng. Yếu so với llgo (build compiler + LLVM).

### P4: bản cài đặt đầu tiên sẽ sai ở đâu (chỉ lộ khi chạy)
1. Thứ tự: writer ghi ngược từ cuối buffer, nên khối extension phải ghi **sau cùng** và theo số **giảm dần**; duyệt tăng dần sẽ đảo thứ tự, lệch byte với proto.Marshal khi có ≥ 2 extension.
2. Duyệt map `extensionFields` không sắp xếp: output không tất định.
3. int32/enum âm: phải sign-extend lên varint 10 byte; ép `uint64(uint32(v))` ra 5 byte.
4. Repeated extension `[packed=true]`: ghi packed; khi đọc phải chấp nhận cả packed và unpacked.
5. Extension kiểu group: wire type StartGroup/EndGroup, không phải bytes.
6. Merge khi một extension xuất hiện nhiều lần: message thì merge, repeated thì nối; giữ cách gọi proto.Unmarshal hiện tại thì mất dữ liệu (bug Merge ở trên).
7. Extension chưa đăng ký phải nằm trong unknownFields và được ghi lại sau field.
8. CloneVT copy struct `ExtensionField` thì list/message bên trong vẫn dùng chung (alias); chỉ lộ khi sửa bản clone.
9. EqualVT: extension đặt bằng giá trị 0 khác với không đặt; list rỗng thì coi như không đặt.

### G1 / G2 / G9
- G1: không có mẫu xử lý extension trong 6 generator (chỉ có đoạn fallback sai ở unmarshal). Đạt.
- G2: cách mã hoá từng kind trên `protoreflect.Value` có sẵn trong `protobuf-go/internal/impl/codec_gen.go` (các hàm `*Value`); agent có thể port máy móc. Rủi ro vừa.
- **G9: rơi một phần.** Đường tắt: tạo message vỏ (`m.ProtoReflect().Type().New()`), chép extension sang, rồi gọi `proto.Size`/`proto.Marshal`/`proto.Equal`/`proto.Clone` trên vỏ. Khoảng 60 dòng là đúng gần hết (kể cả thứ tự, vì protobuf-go tự sắp). Muốn chặn đường tắt thì description phải đòi (a) payload message đi qua MarshalVT/UnmarshalVT của chính nó, (b) UnmarshalVTUnsafe alias string/bytes của extension. Test (a) được vì `MarshalVT` (không strict) ghi oneof trước nên byte khác proto.Marshal; (a) và (b) là ràng buộc cách cài đặt, có thể bị Test Quality hỏi tới. Dù vậy scalar vẫn có thể đi đường tắt qua vỏ một extension.

### Kiểm trùng
- Issue: #62 "Adding support for proto extensions?" (mở, không có phản hồi maintainer), #104 "Extensions are not encoded" (mở). Không có wontfix hay not_planned.
- PR: đã xem toàn bộ 173 PR (`gh pr list --state all --limit 200`): không PR nào về extension. `gh search prs "extension"` / `"extensions"` / `"SetExtension"` / `"extensionFields"` chỉ ra #169, #148, #143 (không liên quan).
- PR #170 (editions/opaque): grep diff không thấy xử lý extension.
- Fork: đã compare 113 fork (2 trang `forks?sort=newest`) với main, lọc commit theo `extension|group|json|delimited`: không có commit extension. Fork đổi tên repo thì compare lỗi và bị bỏ qua (chưa kiểm).

### Tầng phải sửa
`protohelpers/protohelpers.go` (codec runtime cho giá trị extension), `features/size/size.go`, `features/marshal/marshalto.go` (thường + strict), `features/unmarshal/unmarshal.go` (thường/unsafe/unique, bỏ fallback reset), `features/equal/equal.go`, `features/clone/clone.go`, `features/pool/pool.go` (kiểm), `generator/generatedfile.go` (ident helper mới), testproto mới và Makefile.

### Rủi ro và ước lượng
- Đường tắt G9 làm run ngắn; vòng thử chỉ 20–40 s.
- Behavior gói được trong khoảng 9 mệnh đề (G7 đạt).
- Ước lượng: Orion 150–250K, Vega 200–300K. **Khó đạt 500K.**

### 1b. Biến thể gộp: "proto2 extensions và groups"
Gộp ý tưởng 2 vào: extension kiểu group, repeated group, group lồng group, message có extension range nằm trong group. P1/P4 tăng nhẹ (thêm khoảng 4 chỗ sai khi chạy). G7 vẫn trong 2 nhóm quy tắc. Ước lượng 200–350K. Đây là phương án pilot đáng thử nhất của repo, nếu có pilot.

---

## Ý tưởng 2: Group (proto2 group / DELIMITED) đúng ở mọi nơi

### Title
"Repeated groups generate uncompilable code, and singular groups fail to decode"

### Hành vi
- `repeated group` biên dịch được và round-trip đúng; group trong `oneof`; group lồng nhau.
- UnmarshalVT đọc group đúng: kết thúc khi gặp END_GROUP cùng số field, END_GROUP sai số field thì báo lỗi như proto.Unmarshal.

### Hiện trạng (đọc code, chưa kiểm)
- Issue #100: size/marshal/unmarshal coi repeated group như message đơn (`m.Group.SizeVT()` trên slice), không biên dịch được.
- Decode group đơn có vẻ hỏng: `features/unmarshal/unmarshal.go:466-468` đọc tag vào `groupFieldWire`, nhưng lại lấy wire type từ biến ngoài `wire` (`groupWireType := int(wire & 0x7)`, luôn = 3). Kết quả là không bao giờ gặp nhánh END_GROUP, và `Skip` được gọi sau tag thay vì tại tag. Code sinh ra ở `conformance/internal/conformance/test_messages_proto2_vtproto.pb.go:13403`. Ngoài ra không kiểm số field của END_GROUP và không thấy cấp phát `m.Data` khi nil (chưa kiểm). Conformance harness (`conformance_test.go:59-80`) chỉ ghi diff vào log chứ không fail, nên bug có thể chưa bị phát hiện.

### P1
size, marshal, marshal_strict, unmarshal (thường/unsafe), equal (`equal.go:180,224` có GroupKind), clone (`clone.go:74`), pool (`pool.go:58,79`). Khoảng 7 ngữ cảnh, nhưng ở mỗi generator, nhánh repeated message nằm ngay cạnh.

### G1: rơi
Mỗi chỗ là "thêm case vào switch theo mẫu repeated message", chỉ khác wire type. Đây đúng dạng đã thất bại (thêm biến thể theo mẫu có sẵn).

### P2/P3/P4
Oracle proto.Marshal/Unmarshal, mạnh. P3 như ý tưởng 1. P4: thứ tự START/END trong writer ngược, END_GROUP sai số field, group lồng group (depth của `Skip`). Khoảng 3 chỗ.

### Trùng
Issue #100 mở, không có PR; PR #170 không sửa repeated group (grep diff chỉ thấy `GroupKind` ở `generator/layout.go`).

### Ước lượng
80–150K. Chỉ nên dùng làm phần phụ của 1b.

---

## Ý tưởng 3: Feature `json`: MarshalJSONVT / UnmarshalJSONVT tương thích protojson

### Title
"Add a reflection-free protojson-compatible JSON codec feature"

### Hành vi
Output của `MarshalJSONVT()` sau `json.Compact` phải giống byte-for-byte `protojson.Marshal` (options mặc định; protojson cố ý chèn khoảng trắng ngẫu nhiên nên phải compact trước khi so). `UnmarshalJSONVT` chấp nhận và từ chối đúng những input mà `protojson.Unmarshal` chấp nhận/từ chối, và cho cùng message (`proto.Equal`).

### P1
1. Generator mới `features/json`: scalar, int64 dưới dạng chuỗi có ngoặc, float NaN/Infinity/-0, enum theo tên hoặc số khi không biết tên, bytes base64, map (key là chuỗi, key bool), repeated, oneof, optional proto3, group, message không local.
2. WKT trong `types/known/*`: Timestamp (RFC3339, phần lẻ 0/3/6/9 chữ số, giới hạn năm), Duration (dấu, "1.5s"), Struct/Value/ListValue, wrappers, FieldMask (camelCase và lỗi), Any (`@type`, resolver, WKT lồng trong Any), Empty.
3. `protohelpers`: escape chuỗi, lỗi UTF-8, định dạng số.
4. Lexer/parser JSON phía unmarshal.
5. `generator/generatedfile.go`: dispatch sang WKT.
6. Extension (`[pkg.ext]`).

### P2
protojson trong module cache; tuỳ chọn thêm conformance runner (protobuf 21.12, build C++ lúc build image, lâu).

### P4
Mạnh nếu agent không đọc nguồn protojson. Nhưng nguồn đó có sẵn trong GOMODCACHE (`encoding/protojson/encode.go`, `well_known_types.go`, `internal/encoding/json`), nên agent chép được quy tắc. Giống mẫu thất bại "thông báo chuẩn chép được từ GOROOT".

### G2 / trùng
- protojson là cài đặt chuẩn; có generator công khai làm đúng việc này (TheThingsIndustries/protoc-gen-go-json); stackrox PR #14418 "perf(hackathon): MarshalJSON proto generator" (CLOSED); fork ajheflin có commit "Add MarshalToJSON method definition".
- Issue #153 mở; vmg: "not opposed to merging this", nhưng đòi pass conformance.
- Rủi ro cao bị Scope Gate gắn "publicly-solved" hoặc "module độc lập có API nêu tên sẵn".

### Ước lượng
Khối lượng lớn nên run dài (300–600K), nhưng chủ yếu do viết nhiều code chứ không do thử sai. Rủi ro bị DROP ở Scope Gate cao. Không khuyến nghị.

---

## Xếp hạng cuối
1. **1b: extensions + groups** (pilot nếu bắt buộc dùng repo này; kỳ vọng 200–350K, chưa tới 500K).
2. Ý tưởng 1 thuần extensions (150–300K).
3. Ý tưởng 3 JSON (dài nhưng rủi ro trùng/publicly-solved cao).
4. Ý tưởng 2 groups thuần (G1 rơi).

**Đánh giá thẳng: repo không đủ P1–P4 cho khuôn int128.** P3 yếu (vòng thử chỉ 20–40 s, không có bước build nặng). Hướng phủ khắp thật sự (editions/Opaque) đã có PR #170. Hướng còn lại (extensions) có đường tắt qua chính protobuf-go (G9).
