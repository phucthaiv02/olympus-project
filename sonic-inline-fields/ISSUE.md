# Support inline catch-all fields (`json:",inline"`) like encoding/json under GOEXPERIMENT=jsonv2

(Issue viết local, không đăng lên GitHub.)

Người dùng thay `encoding/json` bằng sonic (`ConfigStd`) trong dịch vụ nhận JSON có member tuỳ ý (webhook, config mở rộng). Với Go 1.25+ và `GOEXPERIMENT=jsonv2`, `encoding/json` hiểu `json:",inline"` trên field `map[string]T`/`jsontext.Value`/`json.RawMessage`: member lạ được gom vào field đó khi decode và trải phẳng khi encode (đã kiểm trong `olympus-base-go` Go 1.26.10: v1 facade nhận `inline`, khớp tên không phân biệt hoa thường, cho key trùng). Sonic bỏ qua tag (`internal/resolver/fields.go:98-138` chỉ xét `string`/`omitempty`/`omitzero`), nên đổi sang sonic làm mất dữ liệu.

```go
type Obj struct {
    ID    int                        `json:"id"`
    Extra map[string]json.RawMessage `json:",inline"`
}
// encoding/json (GOEXPERIMENT=jsonv2): Unmarshal `{"id":1,"x":[1, 2],"y":null}` → Extra = {x:[1, 2], y:null}
// sonic: Extra = nil (member lạ bị bỏ) — suy ra từ code, chưa chạy
```

Mong đợi: sonic cho cùng output/lỗi với encoding/json (jsonv2) ở mọi API, option và cả ba đường (JIT mặc định, `SONIC_USE_OPTDEC=1`, `SONIC_ENCODER_USE_VM=1`).
