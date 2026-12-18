/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;
import java.util.function.Supplier;

public class L02Capture {
    int field = 7;
    static int sinit;

    String inst(final int n) {
        final String string = "s" + n;
        final long l = 0x10000000000L;
        final double d = 2.5;
        class Cap {
            int x;
            final /* synthetic */ L02Capture this$0;

            Cap(int n3) {
                L02Capture l02Capture2 = l02Capture;
                Objects.requireNonNull(l02Capture2);
                this.this$0 = l02Capture2;
                this.x = n3;
            }

            String show() {
                return string + this.x + n + l + d + this.this$0.field;
            }
        }
        return new Cap(3).show() + new Cap(this, 4){
            {
                Objects.requireNonNull(l02Capture);
                super(n3);
            }

            @Override
            String show() {
                return "sub" + super.show() + string;
            }
        }.show();
    }

    static String stat(final int n) {
        final String string = "t" + n;
        class User {
            User() {
            }

            String use() {
                class Cap2 {
                    final int y;
                    final /* synthetic */ int val$p;
                    final /* synthetic */ String val$s;

                    Cap2() {
                        this.val$p = n;
                        this.val$s = string;
                        this.y = this.val$p * 2;
                    }

                    String show() {
                        return this.val$s + this.y;
                    }
                }
                return new Cap2(n, string).show() + "|" + string;
            }
        }
        return new User().use();
    }

    static List<Supplier<String>> lambdas(int n) {
        ArrayList<Supplier<String>> arrayList = new ArrayList<Supplier<String>>();
        int n2 = 0;
        while (n2 < n) {
            class K {
                final /* synthetic */ int val$k;

                K(int n) {
                    this.val$k = n;
                }

                String v() {
                    return "k" + this.val$k;
                }
            }
            int n3 = n2++;
            arrayList.add(() -> new K(n3).v());
            arrayList.add(new K(n3)::v);
            Supplier<K> supplier = () -> new K(n3);
            arrayList.add(() -> ((K)supplier.get()).v() + "!");
        }
        return arrayList;
    }

    L02Capture() {
        final int n = 11;
        class InCtor {
            final /* synthetic */ L02Capture this$0;

            InCtor() {
                L02Capture l02Capture2 = l02Capture;
                Objects.requireNonNull(l02Capture2);
                this.this$0 = l02Capture2;
            }

            int g() {
                return n + this.this$0.field;
            }
        }
        this.field = new InCtor().g();
    }

    public static void main(String[] stringArray) {
        L02Capture l02Capture = new L02Capture();
        System.out.println(l02Capture.inst(1) + " " + L02Capture.stat(2) + " " + l02Capture.field + " " + sinit);
        for (Supplier<String> supplier : L02Capture.lambdas(2)) {
            System.out.print(supplier.get() + " ");
        }
        System.out.println();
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
        sinit = new SI(n).g();
    }
}
