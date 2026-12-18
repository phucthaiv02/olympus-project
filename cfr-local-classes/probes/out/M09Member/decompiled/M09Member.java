/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.Objects;

public class M09Member {
    static String f(int n) {
        Out out;
        class Out {
            int a;
            final /* synthetic */ int val$p;

            Out(int n) {
                this.val$p = n;
                this.a = this.val$p;
            }

            static int st() {
                return 42;
            }

            class 1Out.In {
                int b;
                final /* synthetic */ int val$p;
                final /* synthetic */ Out this$0;

                1Out.In() {
                    this.val$p = n;
                    reference v0 = var1_1;
                    Objects.requireNonNull(v0);
                    this.this$0 = v0;
                    this.b = this.this$0.a + 1;
                }

                String s() {
                    return "" + this.this$0.a + this.b + this.val$p;
                }
            }
        }
        Out out2 = out = new Out(n);
        Objects.requireNonNull(out2);
        1Out.In in = new 1Out.In(out2, n);
        return in.s() + Out.st();
    }

    public static void main(String[] stringArray) {
        System.out.println(M09Member.f(5));
    }
}
