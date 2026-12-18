import java.util.*;
public class L03Generic {
  static <T extends Comparable<T>> T best(List<T> in) { class Holder { T val; void offer(T t) { if (val == null || t.compareTo(val) > 0) val = t; } } Holder h = new Holder(); for (T t : in) h.offer(t); return h.val; }
  static <K, V> String pairs(Map<K, V> m) { record P<A, B>(A a, B b) {} List<P<K, V>> l = new ArrayList<>(); for (Map.Entry<K, V> e : m.entrySet()) l.add(new P<>(e.getKey(), e.getValue())); return l.toString(); }
  <E> List<E> twice(E e) { class Tw<X> extends ArrayList<X> { Tw<X> add2(X x) { add(x); add(x); return this; } } return new Tw<E>().add2(e); }
  public static void main(String[] a) { Map<String, Integer> m = new TreeMap<>(); m.put("a", 1); m.put("b", 2); System.out.println(best(List.of(3, 8, 1)) + " " + pairs(m) + " " + new L03Generic().twice("z")); }
}
