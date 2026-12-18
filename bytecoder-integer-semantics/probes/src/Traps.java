public class Traps {
    static int vi(int x) { return x; }
    static long v(long x) { return x; }
    static double vd(double x) { return x; }
    static float vf(float x) { return x; }
    public static void main(String[] args) {
        try { System.out.println("idiv0 " + (vi(5) / vi(0))); } catch (ArithmeticException e) { System.out.println("idiv0 " + e.getClass().getName() + ": " + e.getMessage()); }
        try { System.out.println("irem0 " + (vi(5) % vi(0))); } catch (ArithmeticException e) { System.out.println("irem0 " + e.getClass().getName() + ": " + e.getMessage()); }
        try { System.out.println("ldiv0 " + (v(5) / v(0))); } catch (ArithmeticException e) { System.out.println("ldiv0 " + e.getClass().getName() + ": " + e.getMessage()); }
        try { System.out.println("lrem0 " + (v(5) % v(0))); } catch (ArithmeticException e) { System.out.println("lrem0 " + e.getClass().getName() + ": " + e.getMessage()); }
        System.out.println("imin " + (vi(Integer.MIN_VALUE) / vi(-1)) + " " + (vi(Integer.MIN_VALUE) % vi(-1)));
        System.out.println("lmin " + (v(Long.MIN_VALUE) / v(-1)) + " " + (v(Long.MIN_VALUE) % v(-1)));
        System.out.println("d2i " + (int) vd(1e10) + " " + (int) vd(-1e10) + " " + (int) vd(Double.NaN) + " " + (int) vf(Float.POSITIVE_INFINITY));
        System.out.println("d2l " + (long) vd(1e19) + " " + (long) vd(-1e19) + " " + (long) vd(Double.NaN) + " " + (long) vf(Float.NEGATIVE_INFINITY));
    }
}
