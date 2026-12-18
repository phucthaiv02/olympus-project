/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class M03ThisCtor {
    static String f(int n) {
        class Two {
            final int a;
            final int b;
            final /* synthetic */ int val$p;

            Two(int n, int n2) {
                this(n, n2, n2);
            }

            Two(int n, int n2, int n3) {
                this.val$p = n3;
                this.a = n;
                this.b = n2;
            }

            String s() {
                return this.a + ":" + this.b + ":" + this.val$p;
            }
        }
        return new Two(1, n).s() + new Two(2, 3, n).s();
    }

    public static void main(String[] stringArray) {
        System.out.println(M03ThisCtor.f(9));
    }
}
