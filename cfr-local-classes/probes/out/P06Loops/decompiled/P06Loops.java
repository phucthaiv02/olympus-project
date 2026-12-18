/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class P06Loops {
    static int l1(int[][] nArray) {
        int n = 0;
        int[][] nArray2 = nArray;
        int n2 = nArray2.length;
        block0: for (int i = 0; i < n2; ++i) {
            int[] nArray3;
            for (int n3 : nArray3 = nArray2[i]) {
                if (n3 < 0) continue block0;
                if (n3 > 100) break block0;
                n += n3;
            }
            n *= 2;
        }
        return n;
    }

    static int l2(int n) {
        int n2 = 0;
        int n3 = 0;
        do {
            if (n2 % 3 == 0) {
                ++n2;
                continue;
            }
            n3 += n2;
            ++n2;
        } while (n2 < n);
        return n3;
    }

    static int l3(int n) {
        int n2 = 0;
        if (n <= 5) {
            n2 = n * 7;
        }
        return n2;
    }

    static int l4(int n) {
        int n2 = 0;
        while (n > 0) {
            if ((n2 += n--) <= 20) continue;
            return -n2;
        }
        return n2;
    }

    static boolean l5(int n, int n2, int n3) {
        return n > n2 && n2 > n3 || n < n2 && n2 >= n3 ? (n ^ n3) > 0 : n == n3;
    }

    static int l6(int n) {
        int n2 = 0;
        int n3 = 0;
        for (int i = n; n3 < i; ++n3, --i) {
            if (((n3 & 1) != 0 || i % 3 == 0) && n3 != 4) continue;
            n2 += n3 * i;
        }
        return n2;
    }

    public static void main(String[] stringArray) {
        System.out.println(P06Loops.l1(new int[][]{{1, 2}, {3, -1, 5}, {7}, {200, 9}, {4}}) + " " + P06Loops.l2(10) + " " + P06Loops.l3(3) + P06Loops.l3(9) + " " + P06Loops.l4(4) + " " + P06Loops.l4(10));
        for (int i = 0; i < 4; ++i) {
            System.out.print("" + P06Loops.l5(i, 2, 1) + P06Loops.l5(1, i, 3) + P06Loops.l6(i * 4) + " ");
        }
    }
}
