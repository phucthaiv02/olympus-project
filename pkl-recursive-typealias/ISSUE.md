# Allow recursive type aliases when the recursion goes through a type argument

(Issue tự viết, chỉ lưu local, không đăng lên GitHub. Ý tưởng trùng với issue mở #268 "Support cyclic typealiases" của apple/pkl, milestone Pkl 0.34.0, chưa có PR.)

## Người dùng muốn làm gì

Tôi muốn khai báo kiểu cho dữ liệu dạng cây, ví dụ một giá trị JSON tuỳ ý:

```pkl
typealias Json = Null | Boolean | Number | String | Listing<Json> | Mapping<String, Json>

config: Json = new Listing {
  new Mapping { ["a"] = 1; ["b"] = new Listing { true } }
}
```

Hiện tại mọi type alias tự tham chiếu đều bị từ chối:

```
–– Pkl Error ––
Type alias definitions must not be cyclic.

1 | typealias Json = Null | Boolean | Number | String | Listing<Json> | Mapping<String, Json>
                                                               ^^^^
```

Cách vòng hiện nay là `Listing<Dynamic>` hoặc khai báo class, nên mất kiểm tra kiểu ở các tầng sâu.

## Hành vi mong đợi

- Tham chiếu đệ quy nằm trong type argument của một class generic (`Listing`, `Mapping`, `List`, `Set`, `Map`, `Pair`, `Collection`, ...) là hợp lệ; giá trị được kiểm tra ở mọi độ sâu, và giá trị sai ở tầng sâu cho lỗi type mismatch bình thường.
- Đệ quy qua nhiều alias (kể cả alias ở module được import) và alias generic (`typealias Tree<T> = Pair<T, List<Tree<T>>>`) cũng hợp lệ.
- Alias đệ quy dùng được ở mọi chỗ dùng kiểu: property, tham số và kiểu trả về của hàm, `is`, `as`.
- Vòng không đi qua type argument (`typealias A = String | A`, `A?`, `A(constraint)`, vòng qua union/nullable giữa nhiều alias) vẫn báo "Type alias definitions must not be cyclic.".

## Vì sao suy ra được

Type alias của Pkl được mở rộng tại chỗ dùng, còn kiểm tra phần tử của `Listing`/`Mapping` và các collection chỉ chạy trên giá trị thật, nên một tham chiếu nằm trong type argument luôn được "chặn" bởi một tầng giá trị: mở rộng nó lười là đủ để kết thúc. Đây là kiểu đệ quy "guarded" quen thuộc (TypeScript, Scala, Haskell `type`...). Issue #268 đã được maintainer đưa vào milestone 0.34.0, và các thảo luận #136, #1202 xin đúng tính năng này cho JSON/YAML schema.
