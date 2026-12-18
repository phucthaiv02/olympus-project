public class FloatSem {
    public static void main(String[] args) {
        float a = 0.1f; float b = 0.2f;
        float c = a + b;
        System.out.println("add " + c + " " + (c == 0.3f));
        float x = 16777216f; x = x + 1f;
        System.out.println("prec " + x);
        System.out.println("str " + 1.1f + " " + 1e10f + " " + 100.0f + " " + 1.0E-5f);
        double d = 0.1 + 0.2;
        System.out.println("dstr " + d + " " + 1e21 + " " + 1e-7 + " " + 100.0);
        System.out.println("f2d " + (double) 0.1f);
    }
}
