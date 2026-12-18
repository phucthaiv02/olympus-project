/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;

public class L01Scope {
    static List<Object> keep = new ArrayList<Object>();

    static int f(int n) {
        class Box {
            int v;

            Box(int n) {
                this.v = n;
            }

            public String toString() {
                return "Box" + this.v;
            }
        }
        Box box = null;
        for (int i = 0; i < n; ++i) {
            box = new Box(i);
            keep.add(box);
        }
        return keep.size();
    }

    /*
     * Enabled aggressive block sorting
     */
    static String g(boolean bl) {
        Object object;
        if (bl) {
            class A {
                A() {
                }

                public String toString() {
                    return "A";
                }
            }
            object = new A();
            return object.toString();
        }
        class A {
            A() {
            }

            public String toString() {
                return "A2";
            }
        }
        object = new A();
        return object.toString();
    }

    static String h(int n) {
        switch (n) {
            case 1: {
                class C {
                    C() {
                    }

                    String s() {
                        return "one";
                    }
                }
                return new C().s();
            }
        }
        class C {
            final /* synthetic */ int val$k;

            C(int n) {
                this.val$k = n;
            }

            String s() {
                return "other" + this.val$k;
            }
        }
        return new C(n).s();
    }

    public static void main(String[] stringArray) {
        System.out.println(L01Scope.f(3) + " " + String.valueOf(keep) + " " + L01Scope.g(true) + L01Scope.g(false) + L01Scope.h(1) + L01Scope.h(2));
    }
}
