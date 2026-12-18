import java.util.*; import java.util.function.*; import java.util.stream.*;
public class P05Generics {
  static <T extends Comparable<? super T>> T max(List<? extends T> l) { T m = null; for (T t : l) if (m == null || t.compareTo(m) > 0) m = t; return m; }
  static <K, V> Map<V, List<K>> invert(Map<K, V> m) { Map<V, List<K>> r = new TreeMap<>(); for (Map.Entry<K, V> e : m.entrySet()) r.computeIfAbsent(e.getValue(), k -> new ArrayList<>()).add(e.getKey()); return r; }
  static <T, R> List<R> mapAll(Collection<? extends T> c, Function<? super T, ? extends R> f) { List<R> out = new ArrayList<>(); for (T t : c) out.add(f.apply(t)); return out; }
  public static void main(String[] a) {
    System.out.println(max(Arrays.asList(3, 9, 2)) + " " + max(List.of("b", "a")));
    Map<String, Integer> m = new LinkedHashMap<>(); m.put("x", 1); m.put("y", 2); m.put("z", 1); System.out.println(invert(m));
    System.out.println(mapAll(List.of(1, 2, 3), x -> "v" + x));
    Map<Boolean, List<Integer>> parts = IntStream.range(0, 10).boxed().collect(Collectors.partitioningBy(x -> x % 3 == 0)); System.out.println(parts);
    var grouped = Stream.of("aa", "b", "cc", "ddd").collect(Collectors.groupingBy(String::length, TreeMap::new, Collectors.joining("|"))); System.out.println(grouped);
    List<? extends Number> nums = List.of(1, 2.5, 3L); double s = 0; for (Number n : nums) s += n.doubleValue(); System.out.println(s);
    BiFunction<Integer, Integer, Integer> add = Integer::sum; Supplier<List<String>> sup = ArrayList::new; List<String> ls = sup.get(); ls.add("q"); System.out.println(add.apply(2, 3) + " " + ls);
    Optional<String> op = Optional.of("hi").map(String::toUpperCase).filter(x -> x.length() > 1); System.out.println(op.orElse("none"));
    int[] counter = {0}; Runnable r = () -> counter[0]++; r.run(); r.run(); System.out.println(counter[0]);
    Comparator<String> cmp = Comparator.<String, Integer>comparing(String::length).thenComparing(Comparator.reverseOrder()); List<String> sl = new ArrayList<>(List.of("bb", "a", "cc", "c")); sl.sort(cmp); System.out.println(sl);
  }
}
