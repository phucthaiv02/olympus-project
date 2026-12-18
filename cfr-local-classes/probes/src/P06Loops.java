public class P06Loops {
  static int l1(int[][] g) { int r = 0; outer: for (int[] row : g) { for (int v : row) { if (v < 0) continue outer; if (v > 100) break outer; r += v; } r *= 2; } return r; }
  static int l2(int n) { int i = 0, r = 0; do { if (i % 3 == 0) { i++; continue; } r += i; i++; } while (i < n); return r; }
  static int l3(int n) { int r = 0; lbl: { if (n > 5) break lbl; r = n * 7; } return r; }
  static int l4(int n) { int r = 0; while (true) { if (n <= 0) break; r += n--; if (r > 20) return -r; } return r; }
  static boolean l5(int a, int b, int c) { return (a > b && b > c) || (a < b && !(b < c)) ? (a ^ c) > 0 : a == c; }
  static int l6(int n) { int r = 0; for (int i = 0, j = n; i < j; i++, j--) { if ((i & 1) == 0 && j % 3 != 0 || i == 4) r += i * j; } return r; }
  public static void main(String[] a) {
    System.out.println(l1(new int[][]{{1, 2}, {3, -1, 5}, {7}, {200, 9}, {4}}) + " " + l2(10) + " " + l3(3) + l3(9) + " " + l4(4) + " " + l4(10));
    for (int i = 0; i < 4; i++) System.out.print(l5(i, 2, 1) + "" + l5(1, i, 3) + l6(i * 4) + " ");
  }
}
