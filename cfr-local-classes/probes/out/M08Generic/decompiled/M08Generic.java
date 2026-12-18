/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;

public class M08Generic {
    static <T> List<T> rep(T t, int n) {
        class Acc {
            final List<T> items = new ArrayList();

            Acc() {
            }

            void add(T t) {
                this.items.add(t);
            }
        }
        Acc acc = new Acc();
        for (int i = 0; i < n; ++i) {
            acc.add(t);
        }
        return acc.items;
    }

    public static void main(String[] stringArray) {
        System.out.println(String.valueOf(M08Generic.rep("x", 3)) + " " + String.valueOf(M08Generic.rep(1, 2)));
    }
}
