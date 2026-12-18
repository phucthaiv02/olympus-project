import java.util.*;
public class P04Switch {
  enum Color { RED, GREEN, BLUE }
  static String s1(String s) { switch (s) { case "Aa": return "1"; case "BB": return "2"; case "": return "empty"; default: return "d"; } }
  static int s2(Color c) { return switch (c) { case RED -> 1; case GREEN -> { int z = 5; yield z * 2; } case BLUE -> 3; }; }
  static int s3(int x) { int r = 0; switch (x) { case 1: r += 1; case 2: r += 2; break; case 10: case 11: r = 11; break; default: r = -1; } return r; }
  static String s4(Object o) { return switch (o) { case Integer i when i > 10 -> "big" + i; case Integer i -> "int" + i; case String s -> "str" + s.length(); default -> "other"; }; }
  static int s5(char c) { switch (c) { case 'a': case 'e': return 1; case '\n': return 2; default: return c; } }
  static String s6(String s) { return switch (s) { case "x", "y" -> "xy"; case "Aa", "BB" -> "coll"; default -> { if (s.isEmpty()) yield "E"; yield s.toUpperCase(); } }; }
  static int s7(long v) { int r = 0; outer: for (int i = 0; i < 10; i++) { switch ((int) v + i) { case 3: continue outer; case 7: break outer; default: r += i; } } return r; }
  public static void main(String[] a) {
    for (String s : new String[]{"Aa", "BB", "", "zz"}) System.out.print(s1(s) + s6(s) + " ");
    for (Color c : Color.values()) System.out.print(s2(c)); for (int i = 0; i < 12; i++) System.out.print(s3(i) + ","); System.out.println();
    for (Object o : new Object[]{5, 50, "abc", 1.0}) System.out.print(s4(o) + " "); System.out.println(s5('a') + " " + s5('\n') + " " + s5('z') + " " + s7(1) + s7(0));
  }
}
