import java.util.*; import java.util.function.*;
public class L02Capture {
  int field = 7;
  String inst(int p) { String s = "s" + p; long big = 1L << 40; double d = 2.5; class Cap { int x; Cap(int x) { this.x = x; } String show() { return s + x + p + big + d + field; } } return new Cap(3).show() + new Cap(4) { String show() { return "sub" + super.show() + s; } }.show(); }
  static String stat(int p) { String s = "t" + p; class Cap2 { final int y = p * 2; String show() { return s + y; } } class User { String use() { return new Cap2().show() + "|" + s; } } return new User().use(); }
  static List<Supplier<String>> lambdas(int n) { List<Supplier<String>> out = new ArrayList<>(); for (int i = 0; i < n; i++) { int k = i; class K { String v() { return "k" + k; } } out.add(() -> new K().v()); out.add(new K()::v); Supplier<K> mk = K::new; out.add(() -> mk.get().v() + "!"); } return out; }
  L02Capture() { int ctorLocal = 11; class InCtor { int g() { return ctorLocal + field; } } field = new InCtor().g(); }
  static int sinit; static { int base = 5; class SI { int g() { return base * 3; } } sinit = new SI().g(); }
  public static void main(String[] a) { L02Capture o = new L02Capture(); System.out.println(o.inst(1) + " " + stat(2) + " " + o.field + " " + sinit); for (Supplier<String> s : lambdas(2)) System.out.print(s.get() + " "); System.out.println(); }
}
