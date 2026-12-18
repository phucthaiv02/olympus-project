/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.Objects;

public class M04Ctor {
    final String v;
    static final String S;

    M04Ctor(final int n) {
        class InCtor {
            InCtor() {
                Objects.requireNonNull(m04Ctor);
            }

            int g() {
                return n + 1;
            }
        }
        this.v = "v" + new InCtor().g();
    }

    public static void main(String[] stringArray) {
        System.out.println(new M04Ctor((int)4).v + S);
    }

    static {
        int n = 5;
        class SI {
            final /* synthetic */ int val$base;

            SI(int n) {
                this.val$base = n;
            }

            int g() {
                return this.val$base * 3;
            }
        }
        S = "s" + new SI(n).g();
    }
}
