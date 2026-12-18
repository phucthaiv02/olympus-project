/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class M02Extends {
    static String f(final int n) {
        final String string = "t";
        class Derived
        extends Base {
            Derived() {
                class Base {
                    final /* synthetic */ int val$p;

                    Base(int n) {
                        this.val$p = n;
                    }

                    String who() {
                        return "base" + this.val$p;
                    }
                }
                super(n2);
            }

            @Override
            String who() {
                return "derived" + string + super.who();
            }
        }
        Derived derived = new Derived();
        return ((Base)derived).who() + new Base(n).who();
    }

    public static void main(String[] stringArray) {
        System.out.println(M02Extends.f(1));
    }
}
