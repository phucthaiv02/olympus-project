import java.util.*; import java.util.function.*;
public class P02Inner {
  int base = 10;
  class In { int v; In(int v) { this.v = v + base; } int get() { return v * 2 + base; } }
  static class SIn { final String s; SIn(String s) { this.s = s; } }
  interface Shape { double area(); }
  List<Supplier<Integer>> make(int n) {
    List<Supplier<Integer>> l = new ArrayList<>();
    for (int i = 0; i < n; i++) { final int k = i; class Loc implements Supplier<Integer> { int extra = k * base; public Integer get() { return extra + k; } } l.add(new Loc()); l.add(() -> k + base); l.add(new Supplier<Integer>() { public Integer get() { return k * 100 + base; } }); }
    return l;
  }
  record Pt(int x, int y) { Pt { if (x < 0) throw new IllegalArgumentException(); } int sum() { return x + y; } }
  enum Op { ADD { int ap(int a, int b) { return a + b; } }, MUL { int ap(int a, int b) { return a * b; } }; abstract int ap(int a, int b); }
  static String local() { record R(String a, int b) {} enum E { X, Y } interface I { int f(); } I i = () -> 7; return new R("q", E.Y.ordinal()).toString() + i.f(); }
  public static void main(String[] a) {
    P02Inner o = new P02Inner(); P02Inner.In in = o.new In(3); System.out.println(in.get());
    for (Supplier<Integer> s : o.make(3)) System.out.print(s.get() + " "); System.out.println();
    System.out.println(new Pt(1, 2) + " " + new Pt(3, 4).sum() + " " + new Pt(1,2).equals(new Pt(1,2)));
    for (Op op : Op.values()) System.out.println(op + " " + op.ap(3, 4));
    System.out.println(local());
    Function<Integer, In> ctor = o.new In(0) != null ? (x -> o.new In(x)) : null; System.out.println(ctor.apply(5).get());
  }
}
