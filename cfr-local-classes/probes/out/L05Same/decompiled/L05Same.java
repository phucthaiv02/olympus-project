/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class L05Same {
    static String a() {
        class Item {
            Item() {
            }

            String n() {
                return "a-item";
            }
        }
        return new Item().n();
    }

    static String b() {
        class Item {
            Item() {
            }

            String n() {
                return "b-item";
            }
        }
        return new Item().n();
    }

    static String c() {
        String string = new L05Same.Item().n();
        class Item {
            Item() {
            }

            String n() {
                return "c-local";
            }
        }
        return string + new Item().n();
    }

    public static void main(String[] stringArray) {
        System.out.println(L05Same.a() + L05Same.b() + L05Same.c() + new Item().n());
    }

    static class Item {
        Item() {
        }

        String n() {
            return "member-item";
        }
    }
}
