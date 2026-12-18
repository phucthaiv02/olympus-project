/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.function.Function;

public class M01Lambda {
    public static void main(String[] stringArray) {
        int n = 4;
        Function<Integer, String> function = n2 -> {
            class InL {
                final /* synthetic */ Integer val$x;
                final /* synthetic */ int val$k;

                InL() {
                    this.val$x = n;
                    this.val$k = n2;
                }

                String s() {
                    return "in" + this.val$x + this.val$k;
                }
            }
            return new InL().s();
        };
        System.out.println(function.apply(2) + function.apply(3));
    }
}
