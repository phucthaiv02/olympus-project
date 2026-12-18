/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class M10Shadow {
    static String f() {
        int n;
        Object object = "";
        for (n = 0; n < 2; ++n) {
            int n2 = n * 10;
            class Item {
                final /* synthetic */ int val$j;

                Item(int n) {
                    this.val$j = n;
                }

                int v() {
                    return this.val$j;
                }
            }
            object = (String)object + new Item(n2).v();
        }
        n = 7;
        class Item {
            final /* synthetic */ int val$j;

            Item(int n) {
                this.val$j = n;
            }

            int v() {
                return -this.val$j;
            }
        }
        object = (String)object + new Item(n).v();
        return object;
    }

    public static void main(String[] stringArray) {
        System.out.println(M10Shadow.f());
    }
}
