# Local and anonymous classes: decompiled source does not recompile, or recompiles and runs differently

(Issue tự viết, chỉ lưu local, không đăng lên GitHub.)

## Người dùng muốn gì

Tôi dùng CFR để lấy lại source từ class file rồi sửa và build lại. Với code dùng local class (class khai báo trong method, constructor, initializer hay lambda), local record/enum/interface (Java 16+) và anonymous class, source CFR in ra thường không biên dịch lại được, và có trường hợp biên dịch được nhưng chạy ra kết quả khác.

## Ví dụ

```java
public class M02Extends {
  static String f(int p) {
    String t = "t";
    class Base { String who() { return "base" + p; } }
    class Derived extends Base { String who() { return "derived" + t + super.who(); } }
    Base b = new Derived();
    return b.who() + new Base().who();
  }
  public static void main(String[] a) { System.out.println(f(1)); }
}
```

`javac` (JDK 25) → CFR master (`c4145259`) → `javac` lại: 8 lỗi (`cannot find symbol ... extends Base`, `super(n2)` với biến không tồn tại).

Một ví dụ chạy sai mà không báo lỗi gì (local class trong lambda bắt cả tham số lambda và biến cục bộ):

```java
int k = 4;
Function<Integer, String> f = x -> { class InL { String s() { return "in" + x + k; } } return new InL().s(); };
System.out.println(f.apply(2) + f.apply(3));
```

Gốc in `in24in34`; source dịch ngược biên dịch được nhưng in `in42in43` (hai biến bị bắt đảo chỗ trong constructor sinh ra).

Các trường hợp khác cùng gốc (probe trong `probes/`): local enum/interface in ra với `static` (không hợp lệ trong method), member class của local class in ra tên `1Outer1.Inner1`, anonymous class kế thừa local class có capture truyền sai đối số constructor, local class được dùng từ local class khác bị khai báo sai chỗ và gọi constructor sai số đối số, anonymous class có field riêng (javac 25 gán `this$0` trước `super()`) tham chiếu biến không tồn tại, `K::new` / `new K()::v` với local class có capture.

## Hành vi mong đợi

Source dịch ngược biên dịch lại được bằng cùng `javac` và chạy ra đúng output như chương trình gốc.

## Vì sao suy ra được

CFR là decompiler Java, mục tiêu là source tương đương với class file; CFR đã có hỗ trợ local class ("method scoped classes", commit `c5c922e4` 2013, `ca4e357c` 2018, `f7bd7802` 2018 "method scoped classes in lambdas") và local record/enum từ Java 16, nhưng chưa đúng ở các ngữ cảnh trên.
