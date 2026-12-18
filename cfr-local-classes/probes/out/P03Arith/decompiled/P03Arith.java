/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.lang.invoke.CallSite;
import java.lang.invoke.StringConcatFactory;
import java.util.Arrays;

public class P03Arith {
    public static void main(String[] stringArray) {
        byte by = 120;
        by = (byte)(by + 10);
        short s = 32000;
        s = (short)(s * 3);
        char c = 'z';
        c = (char)(c + 1);
        c = (char)(c + 2);
        int n = 5;
        int n2 = n++;
        ++n;
        n = n2 + n;
        long l = 0x10000000000L;
        float f = 1.1f;
        double d = 0.30000000000000004;
        System.out.println(by + " " + s + " " + c + " " + c + " " + n + " " + (l >>>= 3) + " " + (f *= 3.0f) + " " + d);
        int[] nArray = new int[5];
        int n3 = 0;
        nArray[n3++] = n3;
        nArray[n3] = n3++ * 10;
        int n4 = ++n3;
        nArray[n4] = nArray[n4] + n3;
        System.out.println(Arrays.toString(nArray) + n3);
        int n5 = 97;
        int n6 = n5 + 1;
        char c2 = (char)(n5 + 1);
        System.out.println(n6 + " " + c2 + " B195b");
        boolean bl = true;
        int n7 = bl ? 1 : 99;
        Object object = bl ? Integer.valueOf(1) : "s";
        Double d2 = bl ? 1.0 : 2.0;
        System.out.println(n7 + " " + String.valueOf(object) + " " + String.valueOf(d2));
        Integer n8 = 127;
        Integer n9 = 127;
        Long l2 = 5L;
        System.out.println((n8 == n9) + " " + l2.equals(5) + " " + l2.equals(5L));
        long l3 = Integer.MIN_VALUE;
        long l4 = 0x80000000L;
        System.out.println(l3 + " " + l4 + " -56 25536 2147483647 \uffff0");
        int n10 = 2;
        long l5 = 2L;
        System.out.println(n10 + " " + l5 + " -5 15 -2 " + Math.floorMod(-17, 5));
        CallSite callSite = StringConcatFactory.makeConcatWithConstants("makeConcatWithConstants", new Object[]{"1233abnull1.0"});
        System.out.println((String)((Object)callSite));
        System.out.println("195c");
        byte[] byArray = new byte[]{-1, 127};
        System.out.println((byArray[0] & 0xFF) + " " + byArray[0] + " " + (byArray[0] >>> 4) + " " + ((byArray[0] & 0xFF) >>> 4));
    }
}
