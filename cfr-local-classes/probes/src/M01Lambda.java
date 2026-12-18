import java.util.function.*;
public class M01Lambda { public static void main(String[] a) { int k = 4; Function<Integer, String> f = x -> { class InL { String s() { return "in" + x + k; } } return new InL().s(); }; System.out.println(f.apply(2) + f.apply(3)); } }
