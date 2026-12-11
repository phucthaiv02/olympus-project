# bytedance/sonic — tìm ý tưởng task (khuôn int128)

- Repo: https://github.com/bytedance/sonic (Go, Apache-2.0, slot 2/50)
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/sonic`
- HEAD (main): `c5d26496badb26bed65fb8cfefe9972cbeb06dc4` (2026-12-04, "feat(ast): expose concurrency-safe raw-node detection (#1020)")
- Không chạy được `go test` trên host này, nên mọi "hành vi hiện tại" ghi là **chưa kiểm** trừ khi đọc ra được từ test có sẵn trong repo.

## Kết luận ngắn

Repo **hợp ở mức trung bình**. Chỉ có **một** ý tưởng gần đạt đủ P1–P4: **I1, fallback cho member lạ (`json:",inline"` trên field map / RawMessage)**. Các hướng gợi ý khác đều bị loại: đã có rồi, đã có PR, có một hook chung (agent làm một pre-pass hoặc post-pass là phủ hết), hoặc chỉ là chép mẫu có sẵn. Sonic có nhiều đường code riêng thật (IR encoder → x86 JIT / VM; decoder jitdec (asm) / optdec (Go); resolver; Pretouch), nhưng hầu hết khác biệt *tương thích v1* đều sửa được ở một điểm.

Kiến trúc liên quan (đọc từ code):
- Resolver tag/field (chép `typeFields` từ GOROOT): `internal/resolver/fields.go:49-140`, `internal/resolver/resolver.go:117-185`.
- Encoder: compiler sinh IR `internal/encoder/compiler.go` (struct body `:449-520`, map body `:260-294`), IR `internal/encoder/ir/op.go`, hai backend: x86 JIT `internal/encoder/x86/assembler_regabi_amd64.go` (1222 dòng) và VM `internal/encoder/vm/vm.go` (chọn bằng `SONIC_ENCODER_USE_VM=1`).
- Decoder JIT: compiler IR `internal/decoder/jitdec/compiler.go` (struct body `:1023-1106`, map `:788-835`), assembler `internal/decoder/jitdec/assembler_regabi_amd64.go` (2027 dòng; `_asm_OP_struct_field` `:1796-1863`, `_asm_OP_switch` `:1999`, `_asm_OP_object_next` `:1790`, mapassign `:1001-1090`, `_asm_OP_map_init` `:1572`, `_asm_OP_deref` `:1541`); generic `interface{}` JIT `generic_regabi_amd64.go`.
- Decoder OptDec (Go, `SONIC_USE_OPTDEC=1`, đọc ở init `internal/envs/decode.go:7`): `internal/decoder/optdec/structs.go:24-60`, `compile_struct.go`, `map.go`.
- Fallback non-amd64/arm64: `compat.go`, `encoder/encoder_compat.go`, `decoder/decoder_compat.go` → `encoding/json`.
- Repo có sẵn một "catalog" các khác biệt với `encoding/json`: `docs/sonic-go127-compatibility.md`, `compatibility/catalog_test.go` (MAP-VALUE-REPLACE, SYN-PREMUT, STRING-GONUM, BASE64-ERROR, MARSHAL-ERR-WRAP, ...), kèm bảng "Resolution Triage" nói rõ maintainer định sửa mấy mục nào trước.

---

## I1 (xếp hạng 1, đáng pilot): `json:",inline"` trên field map / RawMessage để giữ member lạ (unknown-member fallback, như encoding/json/v2)

**Title kiểu issue:** "Support an inline catch-all field (`json:\",inline\"`) that collects unknown object members on decode and re-emits them on encode"

**Hành vi người dùng muốn:** khai báo một field `map[string]T` (key kind string) hoặc `json.RawMessage` gắn tag `json:",inline"` trong struct. Khi decode, mọi member không khớp field nào (sau khi đã so khớp case-insensitive/sensitive theo option hiện tại) được đưa vào field đó thay vì bị bỏ; khi encode, nội dung field đó được trải phẳng vào object cha, sau các field thường. Cách làm theo `encoding/json/v2` (`inline`/`unknown`), còn mọi ngữ nghĩa khác giữ nguyên ConfigStd v1.

Ví dụ:
```go
type Obj struct {
    ID    int                        `json:"id"`
    Name  string                     `json:"name,omitempty"`
    Extra map[string]json.RawMessage `json:",inline"`
}
// Unmarshal `{"id":1,"x":[1,2],"Name":"a","y":null}`
//   → ID=1, Name="a" (khớp không phân biệt hoa thường), Extra={"x":[1,2],"y":null}
// Marshal(Obj{ID:1, Extra:{"b":1,"a":2}}) với SortMapKeys → {"id":1,"a":2,"b":1}
```
Hành vi hiện tại: tag `inline` không được nhận (`parseTag` chỉ xét `string`/`omitempty`/`omitzero`, `internal/resolver/fields.go:98-138`). Field `Extra` có lẽ bị coi là field tên "Extra", member lạ bị skip (`_asm_OP_object_next` gọi native `skip_one`), **chưa kiểm** bằng chạy.

Phạm vi hành vi (G7, khoảng 10–12 mệnh đề, ≤ 330 từ): (1) tag `inline` hợp lệ trên `map[K]V` với K kind string, `*map`, `json.RawMessage`; (2) tối đa một field inline trên mỗi struct, tính cả qua embedded struct; vi phạm thì lỗi khi compile/marshal; (3) decode: member không khớp field nào thì vào inline; map nil được cấp phát; embedded pointer nil chứa field inline được cấp phát; (4) giá trị decode theo quy tắc map value của v1 (null → zero value); (5) key lặp lại: giá trị sau thắng; (6) `DisallowUnknownFields` không báo lỗi khi struct có inline; (7) RawMessage: gom thành một object JSON hợp lệ (dạng compact); (8) encode: các entry ra sau mọi field thường; map nil hoặc rỗng, RawMessage rỗng hoặc `null` hay `{}` thì không ra gì, và dấu phẩy phải đúng kể cả khi mọi field thường bị omitempty; (9) thứ tự key theo `SortMapKeys`, escape key theo `EscapeHTML`; (10) RawMessage không phải object thì lỗi khi marshal; (11) khi trùng tên với field thường thì giữ cả hai (v1 cho phép trùng); (12) Pretouch và stream Encoder/Decoder phải cho cùng kết quả.

**P1, các ngữ cảnh (mỗi cái ở hệ con riêng):**
1. Resolver: parse tag, chọn field theo độ sâu embedded, tìm field inline qua embedded/pointer-embedded (`internal/resolver/fields.go:49-140`, `resolver.go:117-185`; `FieldMeta.Path` có `F_deref`).
2. Encoder IR struct body: nối map sau các field, tái dùng `OP_map_iter`/`OP_map_check_key`, dùng cờ `OP_cond_set`/`OP_cond_testc` cho dấu phẩy (`internal/encoder/compiler.go:449-520`, cờ cond trong VM ở `vm/vm.go:281-288`). Phải chạy đúng trên **cả hai backend** x86 JIT và VM, vì cờ cond và stack save/load bị struct lồng bên trong ghi đè.
3. Encoder RawMessage inline: bỏ `{` `}`, compact và validate, xử lý `{}`/`null`/khoảng trắng; hiện chưa có op nào làm việc này nên phải thêm op mới, hoặc gọi Go helper từ x86 asm **và** từ VM.
4. Decoder JIT, đường unknown: `_OP_switch` default → `_OP_object_next` (`jitdec/compiler.go:1044-1060`, asm `:1790`, `:1999`). Cần nhánh mới: index tới field inline, `_OP_deref` (cấp phát embedded pointer), `_OP_map_init`, rồi assign key mà **không parse lại** (key đã bị `_asm_OP_struct_field` tiêu thụ vào `_ARG_sv`, `:1796-1863`). Phải thêm op asm mới hoặc lưu vị trí đầu key để parse lại.
5. Decoder JIT, gom RawMessage: lấy byte thô của value (vị trí trước/sau `skip_one`) rồi nối vào buffer object; buffer phải sống qua GC và có write barrier.
6. Decoder JIT, case-insensitive (`_try_lowercase` `:1846-1855`, gọi `FieldMap.GetCaseInsensitive`) và `DisallowUnknownFields` (`:1860`): nhánh unknown nằm ở cả hai đường.
7. Decoder OptDec: `optdec/structs.go:24-60` (đường `idx == -1`), `compile_struct.go`; map value decoder trong `optdec/map.go`; embedded pointer path.
8. Pretouch / phụ thuộc kiểu: `jitdec/decoder.go:127-160`, `optdec/decoder.go:112-140`, `encoder/compiler.go:50-95` (pretouchRec). Kiểu value của map inline phải được thu thập; đã từng có bug cùng loại (#838/#842 "Depended types' encoder/decoder functions are not all computed during pretouch").
9. Option chạy qua mọi đường: `CopyString` (key của map inline có thể trỏ vào input buffer hoặc buffer unquote tạm), `UseNumber`/`UseInt64` cho `map[string]any`, `ValidateString`, `EscapeHTML`, `SortMapKeys`, `NoNullSliceOrMap`.
10. Stream Decoder/Encoder (`internal/decoder/api/stream.go`, `internal/encoder/stream.go`), dùng lại các đường trên nhưng buffer khác.

Không có hook chung bắt buộc. **Nhưng có đường tắt một phần:** agent có thể chuyển "struct có field inline" sang một Go helper viết bằng reflect (giống cách sonic gọi `Marshaler`/`Unmarshaler`: `_OP_unmarshal`, `OP_marshal`), rồi gọi đệ quy sonic cho từng field. Đi đường này thì phần asm biến mất, nhưng còn nguyên các bẫy option (mục 9), embedded pointer, Pretouch và cả hai backend. Description không cấm được cách này (test không đo hiệu năng).

**P2, oracle:** `encoding/json/v2` (và `encoding/json` v1 chạy trên engine v2) có sẵn trong GOROOT của Go 1.26 khi đặt `GOEXPERIMENT=jsonv2`. Không cần tải gì, chạy offline được, dùng base image `olympus-base-go` có sẵn. Agent tự viết chương trình đối chiếu: `GOEXPERIMENT=jsonv2 go run oracle.go`. **Chưa kiểm:** (a) v1 facade dưới `GOEXPERIMENT=jsonv2` có nhận `inline` không; (b) v2 merge hay replace value của map inline đã có sẵn; (c) cách v2 xử lý trùng tên giữa key inline và field thường. Description phải tự định nghĩa ba điểm này, và hidden test không được dựa vào phần v1/v2 khác nhau. Pilot nên kiểm (a)–(c) trước.

**P3, vòng thử:** mã native là byte array Go, khoảng 9 MB trong `internal/native/{avx2,sse}`, chỉ compile lần đầu (chưa đo, ước 1–2 phút) rồi được cache. Sửa jitdec/encoder thì compile lại khoảng 10–20 s (ước), chạy probe `go run` vài giây. Mỗi vòng khoảng 15–40 s; muốn kiểm cả JIT, OptDec và VM thì phải chạy 3 lần với env khác (`SONIC_USE_OPTDEC=1`, `SONIC_ENCODER_USE_VM=1`), vì env chỉ đọc lúc init. Test của repo (`go test ./...`) nặng hơn nhiều. Đây là mức **trung bình**, đắt hơn brython (~1 s) nhưng rẻ hơn llgo.

**P4, bản cài đặt đầu tiên agent sẽ viết và chỗ nó sai khi chạy:**
1. JIT decode: dùng `sv` sau `struct_field` làm key cho `mapassign_faststr`. Với key có escape (`"a\u0062"`), `sv` trỏ vào buffer unquote tạm hoặc vào input (khi `CopyString` tắt), nên sau đó key bị hỏng hoặc đổi theo input. Chỉ lộ khi có escape hoặc khi input bị tái dùng.
2. JIT decode: cấp phát map hoặc embedded pointer rồi ghi con trỏ vào struct mà không có write barrier, hoặc state `_VAR_sr`/`ss.*` bị call_go ghi đè (xem comment HACK `:1857`). Sẽ crash hoặc "found pointer to free object" dưới GC; đã có tiền lệ #912 và #986.
3. Encoder: dấu phẩy sai khi mọi field thường bị omitempty/omitzero, khi inline map rỗng, hoặc khi value của inline là struct (cờ cond bị struct con xoá). Lộ ở các tổ hợp khác nhau trên JIT và VM.
4. Case-insensitive: member `"ID"` khớp field `id` theo kiểu không phân biệt hoa thường mà vẫn bị đưa vào inline (hoặc ngược lại khi bật `CaseSensitive`), vì hai đường lookup nằm ở hai nhánh asm khác nhau.
5. OptDec chỉ dùng `Path[0].Size` (`structs.go:48`), nên inline nằm trong embedded pointer bị ghi sai offset hoặc nil deref.
6. Pretouch không thu kiểu value của map inline, nên lần chạy đầu sau Pretouch dùng program thiếu và cho kết quả khác.
7. RawMessage: gom thành `{"a":1,"b":2}` sai khi value có khoảng trắng hoặc khi có key lặp; encode RawMessage `null`/`{}` ra `,}` hoặc `{,`.

**Tầng phải sửa:** `internal/resolver/{fields.go,resolver.go}`; `internal/encoder/compiler.go` (+ op mới trong `ir/op.go`, `x86/assembler_regabi_amd64.go`, `vm/vm.go` nếu cần cho RawMessage); `internal/decoder/jitdec/{compiler.go,assembler_regabi_amd64.go}`; `internal/decoder/optdec/{compile_struct.go,structs.go}`; Pretouch ở cả ba nơi; `internal/optcaching`/`internal/caching` nếu cần trả về vị trí key.

**G1:** không có mẫu "unknown-member capture" trong repo. Có các mảnh dùng lại được (map iter, map_init, skip_one, cond flag), nhưng ghép chúng vào đường unknown là việc mới. Inline *struct* thì gần như chép logic embedded, nên **chỉ giữ phần map/RawMessage**. **G2:** v2 cài bằng reflect (`encoding/json/v2/arshal_inlined.go`, `fields.go`), không port từng dòng vào IR/asm được; phần resolver thì có thể tham khảo `fields.go` của v2. Rủi ro Scope Gate "publicly-solved" ở mức trung bình. **G9:** không có thư viện nền nào làm sẵn.

**Kiểm trùng** (gh search prs/issues trên bytedance/sonic, ngày 2026-12-11): từ khoá "inline", "inline map", "inline tag", "unknown fields map", "unknown keys", "unknown members", "extra fields", "catch all", "embedded map", "flatten", "json v2 inline", "jsonv2", "json v2". Không có PR hay issue nào về tính năng này. Các kết quả "inline" đều là inline hàm native/compiler (#615, #619, #370, #287). jsonv2 chỉ có lỗi build (#844, #891, #847) và Go 1.27 (#957, #982). Branch upstream không có branch liên quan (danh sách: `feat/int64tostring`, `feat/opt_omitallempty`, `feat/enc_no_omit_zero_slice`, `fix/tag_changer`, ...). Đã xem branch của 11 fork mới push gần đây, không có gì liên quan; fork `lyf-0116/sonic` có `task/reczz28j3MAIaMdF` nhưng là commit rỗng (0 file đổi). Doc của repo nói "A future v2-style Sonic API, if needed, should be a separate opt-in contract" (`docs/sonic-go127-compatibility.md`, mục JSON Compatibility Model). Đây không phải lời từ chối, và tag là opt-in.

**Rủi ro:** (1) đường tắt Go helper làm task ngắn đi; (2) oracle v2 khác v1 ở nhiều chỗ, description phải khoá ngữ nghĩa cẩn thận, nếu không thì dễ ra unfair fail; (3) hidden test phải chạy ba cấu hình (JIT, OptDec, VM). Làm được bằng subprocess `os.Args[0]` với env, hoặc dùng `encoder.ForceUseVM()` cùng hàm set của `internal/envs`, **chưa kiểm**; (4) vòng thử chỉ ở mức trung bình.

**Ước lượng thật lòng:** khó vừa đến khó. Nếu agent đi đường asm: 350K–550K. Nếu đi đường Go helper: 200K–350K. Tôi đoán trung vị khoảng 300K. Thấp hơn int128 (576K), ngang hoặc cao hơn llgo C union pilot (259K).

---

## I2 (xếp hạng 2, yếu): ngữ nghĩa v1 khi decode vào đích đã có dữ liệu (MAP-VALUE-REPLACE và họ hàng)

**Title:** "ConfigStd: decoding into a non-empty map must replace, not merge, existing values (v1 semantics)". v1 decode mỗi map value vào một zero value mới rồi `SetMapIndex`; sonic thì merge vào slot cũ (đã ghi nhận trong `compatibility/catalog_test.go:561-576`).
- P1 yếu: mọi đường đều đi qua vài hàm mapassign (`jitdec/assembler_regabi_amd64.go:1025-1090`: `mapassign_std`, `mapassign_str_fast`, `mapassign_fastx`, `mapassign_utext`) và các decoder trong `optdec/map.go`. Agent chỉ cần memclr slot sau mapassign là xong, tức chỉ có khoảng 2 điểm hook.
- P2 tốt (encoding/json v1 trong image). P3 trung bình. P4 yếu (memclr trước khi decode gần như đúng luôn).
- Kiểm trùng: chính repo đã xếp mục này vào "first implementation batch" (`docs/sonic-go127-compatibility.md`, Resolution Triage). Cùng vùng code đang có PR open: #1016 "fix(optdec): preserve values on null...", #1012 "preserve slice capacity when decoding empty arrays", và đã merge #989, #914, #751. Rủi ro trùng **cao**, và rơi vào dạng "bugfix có ví dụ vào/ra" (52K). **Không khuyên.**

## I3 (xếp hạng 3, yếu): tag `format:` kiểu v2 cho `[]byte` (`base64url`, `base32`, `hex`, `array`) và `time.Duration` (`sec`, `nano`, `units`)
- P1: chỉ ở mức field (encoder IR → `OP_bin`, asm/VM; jitdec `_OP_bin`; optdec), nên số ngữ cảnh ít.
- G1 yếu: mỗi format là một biến thể của base64 đã có, đúng dạng "thêm biến thể theo mẫu" (81K–126K).
- G9: `cloudwego/base64x` đã làm base64/base64url.
- Kiểm trùng: "format tag", "format base64url" không có kết quả. **Không khuyên.**

---

## Các hướng đã xét và loại (kèm lý do)

| Hướng | Lý do loại | Bằng chứng |
|---|---|---|
| `omitzero` (Go 1.24) + `IsZero()` | Đã có | `internal/resolver/resolver.go:221-226`, `internal/encoder/compiler.go:489-493`, `internal/encoder/omitzero_test.go`; PR #741 (merged), issue #735 |
| Case-insensitive match dùng Unicode case folding | Có PR open; chỉ 2 điểm lookup (`caching`, `optcaching`) | PR #1019 "fix(decoder): case-insensitive field match must use case folding" (open, 2026-11-26) |
| Từ chối key trùng (DisallowDuplicateNames kiểu v2) | Có đường tắt một hook: pre-pass Go (ví dụ dùng `ast` parser) kiểm toàn input trước khi decode, phủ cả struct/map/interface/skip | (suy luận từ thiết kế; native `skip_one` không xét tên) |
| `UnmarshalTypeError` giống hệt v1 (Field path, Struct, Offset) | Dạng "điểm phát lỗi grep được" (142K); có đường tắt post-hoc (đi lại input tới offset lỗi để dựng path); maintainer ghi rõ không đuổi theo metadata lỗi | `docs/sonic-go127-compatibility.md` mục Resolution Triage ("Do not chase backend-specific error metadata") |
| `MARSHAL-ERR-WRAP` (`*json.MarshalerError`) | Bọc lỗi tại các điểm gọi marshaler, grep được | `compatibility/catalog_test.go:621` |
| `STRING-GONUM` (`,string` dùng ngữ pháp strconv) | Chỉ JIT, OptDec đã đúng; một nhóm op `,string` | `compatibility/catalog_test.go:578-640`; `jitdec/compiler.go:1116-1276` |
| `SYN-PREMUT` (JIT ghi trước khi gặp lỗi cú pháp) | Một hook: validate toàn input trước (native `validate_one` đã có) | `compatibility/catalog_test.go:537-559` |
| `encoding.TextAppender` (`AppendText`) | Chép mẫu `TextMarshaler` ở mọi chỗ (G1) | `internal/encoder/compiler.go:137-165, 296-366` |
| Encoder option Int64/Uint64 → string | PR open từ 2024 | PR #723 (open), branch `feat/int64tostring` |
| Option omit mọi giá trị rỗng | PR đã đóng | PR #920 (closed), #926 (closed) |
| `Decoder.Token()` / `InputOffset` | Module độc lập có API nêu tên sẵn (56K) | `docs/sonic-go127-compatibility.md` mục API Surface Gap |
| Map key float/pointer (MAP-F64-ENC, MAP-PTR-ENC) | Hành vi v2, maintainer giữ v1; một điểm `compileMapBodyKey` | `internal/encoder/compiler.go:296-347` |

## Xếp hạng và khuyến nghị

1. **I1, inline/unknown fallback (map + RawMessage):** duy nhất gần đạt P1–P4 và sạch trùng. Nên pilot, nhưng trước khi viết description phải kiểm ba việc trong image Go 1.26: (a) `GOEXPERIMENT=jsonv2` có cho ra oracle `inline` (v2 và v1 facade); (b) thời gian một vòng compile + `go run` probe thật; (c) local-rollout xem agent đi đường asm hay đường Go helper. Nếu agent đi đường helper và dừng dưới khoảng 250K thì bỏ repo.
2. I2: không khuyên (trùng vùng code với PR đang mở, một hook).
3. I3: không khuyên (biến thể theo mẫu).

Nếu I1 pilot không đạt thì kết luận **sonic không hợp với khuôn này**: các khác biệt v1 của nó đều sửa được ở một điểm, còn phần JIT dàn trải có thể bị né bằng Go helper.
