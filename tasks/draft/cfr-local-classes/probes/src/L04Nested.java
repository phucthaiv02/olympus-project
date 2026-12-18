public class L04Nested {
  String tag = "T";
  String run(int n) { class Outer1 { int a = n; class Inner1 { int b = a * 2; String s() { return tag + a + b + n; } } String go() { return new Inner1().s() + new Object() { public String toString() { return "anon" + a + tag; } }; } } return new Outer1().go(); }
  static String deep(int x) { class L1 { String f() { class L2 { String g() { return "L2:" + x; } } return new L2().g() + "/L1"; } } return new L1().f(); }
  static String rec(int x) { record Pt(int a, int b) { Pt { if (a < 0) throw new IllegalArgumentException(); } int sum() { return a + b; } static Pt origin() { return new Pt(0, 0); } } enum Dir { N, S; Dir flip() { return this == N ? S : N; } } interface Op { int ap(int v); } Op dbl = v -> v * 2; return new Pt(x, 1).sum() + " " + Pt.origin() + " " + Dir.N.flip() + " " + dbl.ap(x) + " " + Dir.valueOf("S").ordinal(); }
  public static void main(String[] a) { System.out.println(new L04Nested().run(3) + " " + deep(4) + " " + rec(5)); }
}
