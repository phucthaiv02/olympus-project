/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.TreeMap;

public class L03Generic {
    static <T extends Comparable<T>> T best(List<T> list) {
        class Holder {
            T val;

            Holder() {
            }

            void offer(T t) {
                if (this.val == null || t.compareTo(this.val) > 0) {
                    this.val = t;
                }
            }
        }
        Holder holder = new Holder();
        for (Comparable comparable : list) {
            holder.offer(comparable);
        }
        return holder.val;
    }

    static <K, V> String pairs(Map<K, V> map) {
        record P<A, B>(A a, B b) {
        }
        ArrayList<P<K, V>> arrayList = new ArrayList<P<K, V>>();
        for (Map.Entry<K, V> entry : map.entrySet()) {
            arrayList.add(new P<K, V>(entry.getKey(), entry.getValue()));
        }
        return ((Object)arrayList).toString();
    }

    <E> List<E> twice(E e) {
        class Tw<X>
        extends ArrayList<X> {
            final /* synthetic */ L03Generic this$0;

            Tw(L03Generic l03Generic) {
                L03Generic l03Generic2 = l03Generic;
                Objects.requireNonNull(l03Generic2);
                this.this$0 = l03Generic2;
            }

            Tw<X> add2(X x) {
                this.add(x);
                this.add(x);
                return this;
            }
        }
        return new Tw<E>(this).add2(e);
    }

    public static void main(String[] stringArray) {
        TreeMap<String, Integer> treeMap = new TreeMap<String, Integer>();
        treeMap.put("a", 1);
        treeMap.put("b", 2);
        System.out.println(String.valueOf(L03Generic.best(List.of(Integer.valueOf(3), Integer.valueOf(8), Integer.valueOf(1)))) + " " + L03Generic.pairs(treeMap) + " " + String.valueOf(new L03Generic().twice("z")));
    }
}
