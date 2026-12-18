/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;
import java.util.function.Function;
import java.util.function.Supplier;

public class P02Inner {
    int base = 10;

    List<Supplier<Integer>> make(int n) {
        ArrayList<Supplier<Integer>> arrayList = new ArrayList<Supplier<Integer>>();
        int n2 = 0;
        while (n2 < n) {
            final int n3 = n2++;
            class Loc
            implements Supplier<Integer> {
                int extra;
                final /* synthetic */ P02Inner this$0;

                Loc() {
                    P02Inner p02Inner2 = p02Inner;
                    Objects.requireNonNull(p02Inner2);
                    this.this$0 = p02Inner2;
                    this.extra = n3 * this.this$0.base;
                }

                @Override
                public Integer get() {
                    return this.extra + n3;
                }
            }
            arrayList.add(new Loc());
            arrayList.add(() -> n3 + this.base);
            arrayList.add(new Supplier<Integer>(){
                final /* synthetic */ P02Inner this$0;
                {
                    P02Inner p02Inner2 = p02Inner;
                    Objects.requireNonNull(p02Inner2);
                    this.this$0 = p02Inner2;
                }

                @Override
                public Integer get() {
                    return n3 * 100 + this.this$0.base;
                }
            });
        }
        return arrayList;
    }

    static String local() {
        static interface I {
            public int f();
        }
        I i = () -> 7;
        static enum E {
            X,
            Y;

        }
        record R(String a, int b) {
        }
        return new R("q", E.Y.ordinal()).toString() + i.f();
    }

    public static void main(String[] stringArray) {
        P02Inner p02Inner;
        P02Inner p02Inner2 = p02Inner = new P02Inner();
        Objects.requireNonNull(p02Inner2);
        In in = new In(p02Inner2, 3);
        System.out.println(in.get());
        for (Supplier<Integer> supplier : p02Inner.make(3)) {
            System.out.print(String.valueOf(supplier.get()) + " ");
        }
        System.out.println();
        System.out.println(String.valueOf(new Pt(1, 2)) + " " + new Pt(3, 4).sum() + " " + new Pt(1, 2).equals(new Pt(1, 2)));
        for (Op op : Op.values()) {
            System.out.println(String.valueOf((Object)op) + " " + op.ap(3, 4));
        }
        System.out.println(P02Inner.local());
        P02Inner p02Inner3 = p02Inner;
        Objects.requireNonNull(p02Inner3);
        Function<Integer, In> function = new In(p02Inner3, 0) != null ? n -> {
            P02Inner p02Inner2 = p02Inner;
            Objects.requireNonNull(p02Inner2);
            return new In(p02Inner2, (int)n);
        } : null;
        System.out.println(((In)function.apply(5)).get());
    }

    class In {
        int v;
        final /* synthetic */ P02Inner this$0;

        In(P02Inner p02Inner, int n) {
            P02Inner p02Inner2 = p02Inner;
            Objects.requireNonNull(p02Inner2);
            this.this$0 = p02Inner2;
            this.v = n + p02Inner.base;
        }

        int get() {
            return this.v * 2 + this.this$0.base;
        }
    }

    record Pt(int x, int y) {
        Pt {
            if (x < 0) {
                throw new IllegalArgumentException();
            }
        }

        int sum() {
            return this.x + this.y;
        }
    }

    static enum Op {
        ADD{

            @Override
            int ap(int n, int n2) {
                return n + n2;
            }
        }
        ,
        MUL{

            @Override
            int ap(int n, int n2) {
                return n * n2;
            }
        };


        abstract int ap(int var1, int var2);
    }

    static interface Shape {
        public double area();
    }

    static class SIn {
        final String s;

        SIn(String string) {
            this.s = string;
        }
    }
}
