public class IntArithNoTrap {
    static int vi(int x) { return x; }
    static double vd(double x) { return x; }
    public static void main(String[] args) {
        int a = vi(Integer.MAX_VALUE);
        System.out.println("add " + (a + vi(1)));
        System.out.println("mul " + (a * a) + " " + (vi(0x9E3779B9) * vi(0x12345)));
        System.out.println("div " + (vi(-7) / vi(2)) + " " + (vi(7) / vi(-2)));
        System.out.println("rem " + (vi(-7) % vi(2)));
        System.out.println("shl " + (vi(1) << vi(33)) + " " + (vi(-1) >>> vi(33)));
        byte by = (byte) vi(200); short sh = (short) vi(70000); char ch = (char) vi(-1);
        System.out.println("narrow " + by + " " + sh + " " + (int) ch);
        byte[] bytes = new byte[2]; bytes[0] = (byte) vi(0xFF); bytes[1] = (byte) (bytes[0] + 1);
        System.out.println("bytes " + bytes[0] + " " + bytes[1]);
        int h = 0; for (int k = 0; k < 100; k++) h = h * 1000003 ^ k;
        System.out.println("hash " + h + " " + "hello world, this is a test string".hashCode());
    }
}
