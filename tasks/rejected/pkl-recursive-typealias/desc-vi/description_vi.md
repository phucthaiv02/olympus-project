Cho phép một type alias tham chiếu đến chính nó, khi tham chiếu đó nằm trong type argument của một class generic như `Listing`, `Mapping`, `List`, `Set`, `Map`, `Pair` hoặc `Collection`. Tôi muốn mô tả dữ liệu kiểu JSON bằng `typealias Json = Null|Boolean|Number|String|Listing<Json>|Mapping<String, Json>`. Khi đó `x: Json = new Listing { new Mapping { ["a"] = 1 } }` phải render bình thường.

Giá trị phải được kiểm tra kiểu ở mọi độ sâu. Ví dụ `x: Json = new Listing { new Listing { 1.ms } }` phải thất bại với lỗi type mismatch thông thường cho phần tử `1.ms` bên trong. Nó không được chấp nhận giá trị, không được treo và không được tràn stack. Một key sai kiểu của `Mapping` hay `Map` ở tầng sâu cũng phải bị báo lỗi như vậy.

Vòng đệ quy cũng có thể đi qua nhiều alias, kể cả alias nằm trong một module khác được import. Ví dụ với `Foo = Int|List<Bar>`, `Bar = Set<Baz>` và `Baz = Map<String, Foo>`, alias nào trong vòng cũng dùng làm kiểu được. Alias generic cũng phải đệ quy được, ví dụ `typealias Tree<T> = Pair<T, List<Tree<T>>>`. Khi đó `Tree<Int>` kiểm tra rằng giá trị ở mọi tầng là `Int`.

Alias đệ quy dùng được ở mọi chỗ dùng một kiểu: kiểu của property, kiểu tham số và kiểu trả về của hàm, `is` và `as`. Với `is`, kết quả là `false` nếu có một giá trị sai kiểu ở bất kỳ độ sâu nào.

Một vòng không đi qua type argument nào thì vẫn phải báo lỗi "Type alias definitions must not be cyclic.". Ví dụ `typealias A = String|A`, `typealias A = A?`, `typealias A = A(this != null)`, hoặc hai alias tham chiếu nhau chỉ qua union hay nullable. Mỗi vòng phải tự đi qua một type argument. Vì vậy `typealias A = Listing<B>` cùng với `typealias B = Int|B` vẫn là lỗi.
