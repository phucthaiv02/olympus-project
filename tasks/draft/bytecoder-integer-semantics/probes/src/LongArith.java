public class LongArith {
    static long sfield = 0x123456789ABCDEFL;
    long ifield = -0x7EDCBA9876543210L;
    static long v(long x) { return x; }
    static int vi(int x) { return x; }
    public static void main(String[] args) {
        long a = v(0x7FFFFFFFFFFFFFFFL);
        long b = v(3_000_000_000L);
        long big = v(9007199254740993L);
        long one = v(1L);
        long m1 = v(-1L);
        System.out.println("const " + big + " " + v(Long.MIN_VALUE));
        System.out.println("add " + (a + one) + " " + (big + one));
        System.out.println("mul " + (b * b) + " " + (b * v(7)) + " " + (a * a));
        System.out.println("sub " + (v(Long.MIN_VALUE) - one));
        System.out.println("div " + (v(-7L) / v(2L)) + " " + (big / v(3)) + " " + (v(Long.MIN_VALUE) / m1));
        System.out.println("rem " + (v(-7L) % v(3L)) + " " + (big % v(10)));
        System.out.println("shl " + (one << vi(40)) + " " + (one << vi(63)) + " " + (one << vi(64)) + " " + (one << vi(65)));
        System.out.println("shr " + (m1 >> vi(40)) + " " + (a >> vi(33)));
        System.out.println("ushr " + (m1 >>> vi(1)) + " " + (m1 >>> vi(60)));
        System.out.println("and " + (a & v(0xFFFF0000FFFFL)) + " or " + (b | (one << vi(50))) + " xor " + (a ^ m1));
        System.out.println("neg " + (-v(Long.MIN_VALUE)) + " " + (-big));
        System.out.println("cmp " + (big > big - one ? "gt" : "le") + " " + (big == big + one ? "eq" : "ne") + " " + Long.compare(big, big + one));
        System.out.println("fields " + sfield + " " + new LongArith().ifield);
        long acc = 0;
        for (int i = 0; i < 70; i++) acc = acc * 31 + i;
        System.out.println("loop " + acc);
        long fnv = 0xcbf29ce484222325L;
        for (char c : "hello".toCharArray()) { fnv ^= c; fnv *= 0x100000001b3L; }
        System.out.println("fnv " + fnv);
        try { System.out.println("div0 " + (big / v(0))); } catch (ArithmeticException e) { System.out.println("div0 caught " + e.getMessage()); }
    }
}
