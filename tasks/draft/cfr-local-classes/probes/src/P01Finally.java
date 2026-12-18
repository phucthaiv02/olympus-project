import java.util.*;
public class P01Finally {
  static List<String> log = new ArrayList<>();
  static int f1(int x) { try { if (x > 2) return x * 2; log.add("t" + x); } finally { log.add("f" + x); } return -1; }
  static int f2(int x) { int r = 0; for (int i = 0; i < x; i++) { try { if (i == 1) continue; if (i == 3) break; r += i; } finally { r += 100; } } return r; }
  static int f3(int x) { try { try { if (x == 0) throw new IllegalStateException("a"); return 1; } finally { log.add("in" + x); if (x == 1) throw new RuntimeException("b"); } } catch (RuntimeException e) { log.add(e.getMessage()); return 2; } finally { log.add("out" + x); } }
  @SuppressWarnings("finally") static int f4(int x) { try { return x; } finally { if (x > 5) return 99; } }
  static int f5(int x) { int y = x; try { y++; return y; } finally { y += 10; log.add("y" + y); } }
  static String f6(Object lock, int n) { StringBuilder sb = new StringBuilder(); synchronized (lock) { for (int i = 0; i < n; i++) { if (i == 2) continue; sb.append(i); if (i == 4) return sb.toString(); } } return sb.append("!").toString(); }
  public static void main(String[] a) {
    for (int i = 0; i < 5; i++) System.out.println(f1(i) + " " + f2(i) + " " + f3(i) + " " + f4(i * 3) + " " + f5(i) + " " + f6(log, i * 2));
    System.out.println(log);
  }
}
