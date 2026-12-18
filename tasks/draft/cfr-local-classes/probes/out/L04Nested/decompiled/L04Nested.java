/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.Objects;

public class L04Nested {
    String tag = "T";

    String run(final int n) {
        class Outer1 {
            int a;
            final /* synthetic */ L04Nested this$0;

            Outer1() {
                L04Nested l04Nested2 = l04Nested;
                Objects.requireNonNull(l04Nested2);
                this.this$0 = l04Nested2;
                this.a = n;
            }

            String go() {
                return new 1Outer1.Inner1(this, n).s() + String.valueOf(new Object(this){
                    final /* synthetic */ Outer1 this$1;
                    {
                        Outer1 outer12 = outer1;
                        Objects.requireNonNull(outer12);
                        this.this$1 = outer12;
                    }

                    public String toString() {
                        return "anon" + this.this$1.a + this.this$1.this$0.tag;
                    }
                });
            }

            class 1Outer1.Inner1 {
                int b;
                final /* synthetic */ int val$n;
                final /* synthetic */ Outer1 this$1;

                1Outer1.Inner1() {
                    this.val$n = n;
                    reference v0 = var1_1;
                    Objects.requireNonNull(v0);
                    this.this$1 = v0;
                    this.b = this.this$1.a * 2;
                }

                String s() {
                    return this.this$1.this$0.tag + this.this$1.a + this.b + this.val$n;
                }
            }
        }
        return new Outer1().go();
    }

    static String deep(int n) {
        class L1 {
            final /* synthetic */ int val$x;

            L1(int n) {
                this.val$x = n;
            }

            String f() {
                class L2 {
                    L2() {
                        Objects.requireNonNull(l1);
                    }

                    String g() {
                        return "L2:" + val$x;
                    }
                }
                return new L2().g() + "/L1";
            }
        }
        return new L1(n).f();
    }

    static String rec(int n2) {
        static interface Op {
            public int ap(int var1);
        }
        Op op = n -> n * 2;
        static enum Dir {
            N,
            S;


            Dir flip() {
                return this == N ? S : N;
            }
        }
        record Pt(int a, int b) {
            Pt {
                if (a < 0) {
                    throw new IllegalArgumentException();
                }
            }

            int sum() {
                return this.a + this.b;
            }

            static Pt origin() {
                return new Pt(0, 0);
            }
        }
        return new Pt(n2, 1).sum() + " " + String.valueOf(Pt.origin()) + " " + String.valueOf((Object)Dir.N.flip()) + " " + op.ap(n2) + " " + Dir.valueOf("S").ordinal();
    }

    public static void main(String[] stringArray) {
        System.out.println(new L04Nested().run(3) + " " + L04Nested.deep(4) + " " + L04Nested.rec(5));
    }
}
