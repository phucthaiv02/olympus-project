public class P08Instanceof {
  sealed interface Sh permits Ci, Sq {} record Ci(double r) implements Sh {} record Sq(double s) implements Sh {}
  static String f(Object o) { if (!(o instanceof String s)) return "no"; return s.trim(); }
  static int g(Object o) { if (o instanceof Integer i && i > 3) return i * 2; if (o instanceof CharSequence cs && cs.length() > 2 || o == null) return 1; return 0; }
  static double area(Sh sh) { return switch (sh) { case Ci c -> Math.PI * c.r() * c.r(); case Sq q -> q.s() * q.s(); }; }
  static String h(Object o) { while (!(o instanceof String s)) { o = String.valueOf(o); } return s + "!"; }
  public static void main(String[] a) { System.out.println(f(" x ") + f(3) + g(5) + g(1) + g("abc") + g(null) + " " + area(new Ci(1)) + " " + area(new Sq(2)) + h(5)); }
}
