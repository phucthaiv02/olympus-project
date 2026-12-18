import java.util.function.LongUnaryOperator;
import java.util.function.Supplier;
public class LongConv {
    static long v(long x) { return x; }
    static double vd(double x) { return x; }
    static int vi(int x) { return x; }
    public static void main(String[] args) {
        System.out.println("d2l " + (long) vd(1e10) + " " + (long) vd(1e19) + " " + (long) vd(-1e19) + " " + (long) vd(Double.NaN) + " " + (long) vd(-2.5));
        float f = (float) vd(3e9);
        System.out.println("f2l " + (long) f);
        long l = v(123456789012345L);
        System.out.println("l2i " + (int) l + " " + (int) v(0x80000000L));
        System.out.println("l2d " + (double) v(Long.MAX_VALUE) + " l2f " + (float) l);
        int i = vi(-5);
        long w = i;
        System.out.println("i2l " + w + " " + (w >>> 1));
        System.out.println("l2b " + (byte) l + " l2c " + (int) (char) l + " l2s " + (short) l);
        long[] arr = new long[3];
        arr[0] = v(1L << 50); arr[1] = arr[0] * 3 + 1;
        System.out.println("arr " + arr[0] + " " + arr[1] + " " + arr[2] + " " + (arr[2] + 1));
        Long boxed = l * 1000;
        System.out.println("box " + boxed + " " + boxed.hashCode() + " " + Long.hashCode(v(-1L << 40)) + " " + boxed.equals(Long.valueOf(l * 1000)));
        System.out.println("str " + Long.toString(-l, 16) + " " + Long.toHexString(v(-1L)));
        System.out.println("parse " + Long.parseLong("-9223372036854775808") + " " + Long.parseLong("7fffffffffffffff", 16) + " " + Long.valueOf("123456789012345678"));
        System.out.println("bits " + Long.bitCount(v(-1L)) + " " + Long.numberOfLeadingZeros(v(1L << 40)) + " " + Long.numberOfTrailingZeros(v(1L << 40)));
        System.out.println("dbits " + Double.doubleToLongBits(vd(1.5)) + " " + Double.longBitsToDouble(v(0x400921FB54442D18L)));
        System.out.println("math " + Math.abs(v(Long.MIN_VALUE + 1)) + " " + Math.max(v(1L << 40), v(3L)) + " " + Math.min(v(-1L << 60), v(3L)) + " " + Math.floorDiv(v(-7L), v(2L)) + " " + Math.floorMod(v(-7L), v(3L)));
        System.out.println("sb " + new StringBuilder().append(v(1L << 62)).toString());
        LongUnaryOperator op = x -> x * 1000003L + 7;
        System.out.println("lambda " + op.applyAsLong(v(1L << 45)));
        Supplier<Long> sup = () -> v(1L << 55);
        System.out.println("supplier " + sup.get());
        java.util.Random r = new java.util.Random(42);
        System.out.println("random " + r.nextInt() + " " + r.nextLong() + " " + r.nextInt(100) + " " + r.nextDouble());
        java.util.HashMap<Long, String> m = new java.util.HashMap<>();
        m.put(v(1L << 40), "a"); m.put(v((1L << 40) + 1), "b");
        System.out.println("map " + m.get(v(1L << 40)) + m.get(v((1L << 40) + 1)) + " " + m.size());
        long t = System.currentTimeMillis();
        System.out.println("time " + (t > 1600000000000L ? "ok" : "bad") + " " + (t / 1000 > 1600000000L ? "ok" : "bad"));
    }
}
