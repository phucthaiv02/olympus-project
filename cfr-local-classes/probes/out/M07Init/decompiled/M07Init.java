/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class M07Init {
    static String f(final int n, final String string) {
        class Fi {
            int a;
            String b;
            final int c;

            Fi() {
                this.a = n * 2;
                this.b = string + this.a;
                this.c = this.a + n;
            }

            String s() {
                return this.a + this.b + this.c;
            }
        }
        return new Fi().s();
    }

    public static void main(String[] stringArray) {
        System.out.println(M07Init.f(3, "q"));
    }
}
