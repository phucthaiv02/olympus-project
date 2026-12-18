import java.util.*;
public class P07TWR {
  static List<String> log = new ArrayList<>();
  static class Res implements AutoCloseable { final String n; final boolean fail; Res(String n, boolean fail) { this.n = n; this.fail = fail; log.add("open " + n); } public void close() throws Exception { log.add("close " + n); if (fail) throw new Exception("close-" + n); } }
  static int t1(int mode) { try (Res a = new Res("a", mode == 1); Res b = new Res("b", mode == 2)) { if (mode == 3) throw new IllegalStateException("body"); if (mode == 4) return 44; log.add("body"); } catch (Exception e) { log.add("caught " + e.getMessage() + " supp=" + e.getSuppressed().length); return -1; } finally { log.add("fin"); } return mode; }
  static String t2(Res r) throws Exception { try (r; Res q = new Res("q", false)) { return r.n + q.n; } }
  public static void main(String[] a) throws Exception { for (int i = 0; i < 5; i++) System.out.println(t1(i)); System.out.println(t2(new Res("z", false))); System.out.println(log); }
}
