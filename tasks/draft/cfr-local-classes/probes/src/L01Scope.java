import java.util.*;
public class L01Scope {
  static List<Object> keep = new ArrayList<>();
  static int f(int n) { Object last = null; for (int i = 0; i < n; i++) { class Box { int v; Box(int v) { this.v = v; } public String toString() { return "Box" + v; } } last = new Box(i); keep.add(last); } return keep.size(); }
  static String g(boolean b) { Object o; if (b) { class A { public String toString() { return "A"; } } o = new A(); } else { class A { public String toString() { return "A2"; } } o = new A(); } return o.toString(); }
  static String h(int k) { switch (k) { case 1: { class C { String s() { return "one"; } } return new C().s(); } default: { class C { String s() { return "other" + k; } } return new C().s(); } } }
  public static void main(String[] a) { System.out.println(f(3) + " " + keep + " " + g(true) + g(false) + h(1) + h(2)); }
}
