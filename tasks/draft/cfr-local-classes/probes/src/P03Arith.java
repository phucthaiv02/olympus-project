public class P03Arith {
  public static void main(String[] a) {
    byte b = 120; b += 10; short s = 32000; s *= 3; char c = 'z'; c++; c += 2; int i = 5; i = i++ + ++i; long l = 1L << 40; l >>>= 3; float f = 1.1f; f *= 3; double d = 0.1 + 0.2;
    System.out.println(b + " " + s + " " + (int) c + " " + c + " " + i + " " + l + " " + f + " " + d);
    int[] arr = new int[5]; int k = 0; arr[k++] = k; arr[k] = k++ * 10; arr[++k] += k; System.out.println(java.util.Arrays.toString(arr) + k);
    char ch = 'a'; int x = ch + 1; char ch2 = (char) (ch + 1); System.out.println(x + " " + ch2 + " " + (char) 66 + ('a' + 'b') + (char)('a' + 1));
    boolean t = true; int y = t ? 1 : 'c'; Object o = t ? 1 : "s"; Object o2 = t ? 1 : 2.0; System.out.println(y + " " + o + " " + o2);
    Integer boxed = 127, boxed2 = 127; Long lb = 5L; System.out.println((boxed == boxed2) + " " + lb.equals(5) + " " + lb.equals(5L));
    long big = Integer.MAX_VALUE + 1; long big2 = Integer.MAX_VALUE + 1L; System.out.println(big + " " + big2 + " " + (byte) 200 + " " + (short) -40000 + " " + (int) 3.99e10 + " " + (char) -1 + 0);
    int sh = 1 << 33; long shl = 1L << 65; System.out.println(sh + " " + shl + " " + (-17 >> 2) + " " + (-17 >>> 28) + " " + (-17 % 5) + " " + Math.floorMod(-17, 5));
    String str = "" + 1 + 2 + '3' + (1 + 2) + 'a' + 'b' + null + 1.0f; System.out.println(str); System.out.println('a' + 'b' + "c");
    byte[] bs = {(byte) 0xff, 0x7f}; System.out.println((bs[0] & 0xff) + " " + bs[0] + " " + (bs[0] >>> 4) + " " + ((bs[0] & 0xff) >>> 4));
  }
}
