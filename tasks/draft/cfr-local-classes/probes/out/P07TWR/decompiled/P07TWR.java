/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;

public class P07TWR {
    static List<String> log = new ArrayList<String>();

    /*
     * WARNING - Removed try catching itself - possible behaviour change.
     */
    static int t1(int n) {
        try (Res res = new Res("a", n == 1);
             Res res2 = new Res("b", n == 2);){
            if (n == 3) {
                throw new IllegalStateException("body");
            }
            if (n == 4) {
                int n2 = 44;
                return n2;
            }
            log.add("body");
        } catch (Exception exception) {
            log.add("caught " + exception.getMessage() + " supp=" + exception.getSuppressed().length);
            int n3 = -1;
            return n3;
        } finally {
            log.add("fin");
        }
        return n;
    }

    static String t2(Res res) throws Exception {
        try (Res res2 = res;){
            String string;
            try (Res res3 = new Res("q", false);){
                string = res.n + res3.n;
            }
            return string;
        }
    }

    public static void main(String[] stringArray) throws Exception {
        for (int i = 0; i < 5; ++i) {
            System.out.println(P07TWR.t1(i));
        }
        System.out.println(P07TWR.t2(new Res("z", false)));
        System.out.println(log);
    }

    static class Res
    implements AutoCloseable {
        final String n;
        final boolean fail;

        Res(String string, boolean bl) {
            this.n = string;
            this.fail = bl;
            log.add("open " + string);
        }

        @Override
        public void close() throws Exception {
            log.add("close " + this.n);
            if (this.fail) {
                throw new Exception("close-" + this.n);
            }
        }
    }
}
