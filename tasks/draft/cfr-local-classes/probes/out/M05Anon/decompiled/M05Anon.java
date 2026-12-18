/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.Objects;

public class M05Anon {
    int fld = 3;
    List<Runnable> rs = new ArrayList<Runnable>();

    String go(final int n) {
        final StringBuilder stringBuilder = new StringBuilder();
        Runnable runnable = new Runnable(){
            int count;
            final /* synthetic */ M05Anon this$0;
            {
                M05Anon m05Anon2 = m05Anon;
                Objects.requireNonNull(m05Anon2);
                this.this$0 = m05Anon2;
            }

            @Override
            public void run() {
                ++this.count;
                stringBuilder.append(n).append(this.this$0.fld).append(this.count);
            }
        };
        runnable.run();
        runnable.run();
        Comparator<String> comparator = new Comparator<String>(this){
            {
                Objects.requireNonNull(m05Anon);
            }

            @Override
            public int compare(String string, String string2) {
                return (string.length() - string2.length()) * n;
            }
        };
        ArrayList<String> arrayList = new ArrayList<String>(List.of("ccc", "a", "bb"));
        arrayList.sort(comparator);
        return String.valueOf(stringBuilder) + String.valueOf(arrayList);
    }

    public static void main(String[] stringArray) {
        System.out.println(new M05Anon().go(1) + new M05Anon().go(-1));
    }
}
