/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collection;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.TreeMap;
import java.util.function.BiFunction;
import java.util.function.Function;
import java.util.function.Supplier;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
import java.util.stream.Stream;

public class P05Generics {
    static <T extends Comparable<? super T>> T max(List<? extends T> list) {
        Comparable comparable = null;
        for (Comparable comparable2 : list) {
            if (comparable != null && comparable2.compareTo(comparable) <= 0) continue;
            comparable = comparable2;
        }
        return (T)comparable;
    }

    static <K, V> Map<V, List<K>> invert(Map<K, V> map) {
        TreeMap<Object, List> treeMap = new TreeMap<Object, List>();
        for (Map.Entry<K, V> entry : map.entrySet()) {
            treeMap.computeIfAbsent(entry.getValue(), object -> new ArrayList()).add(entry.getKey());
        }
        return treeMap;
    }

    static <T, R> List<R> mapAll(Collection<? extends T> collection, Function<? super T, ? extends R> function) {
        ArrayList<R> arrayList = new ArrayList<R>();
        for (T t : collection) {
            arrayList.add(function.apply(t));
        }
        return arrayList;
    }

    public static void main(String[] stringArray) {
        System.out.println(String.valueOf(P05Generics.max(Arrays.asList(3, 9, 2))) + " " + P05Generics.max(List.of("b", "a")));
        LinkedHashMap<String, Integer> linkedHashMap = new LinkedHashMap<String, Integer>();
        linkedHashMap.put("x", 1);
        linkedHashMap.put("y", 2);
        linkedHashMap.put("z", 1);
        System.out.println(P05Generics.invert(linkedHashMap));
        System.out.println(P05Generics.mapAll(List.of(Integer.valueOf(1), Integer.valueOf(2), Integer.valueOf(3)), n -> "v" + n));
        Map<Boolean, List<Integer>> map = IntStream.range(0, 10).boxed().collect(Collectors.partitioningBy(n -> n % 3 == 0));
        System.out.println(map);
        TreeMap treeMap = Stream.of("aa", "b", "cc", "ddd").collect(Collectors.groupingBy(String::length, TreeMap::new, Collectors.joining("|")));
        System.out.println(treeMap);
        List<Long> list = List.of(Integer.valueOf(1), Double.valueOf(2.5), Long.valueOf(3L));
        double d = 0.0;
        for (Number object2 : list) {
            d += object2.doubleValue();
        }
        System.out.println(d);
        BiFunction<Integer, Integer, Integer> biFunction = Integer::sum;
        Supplier<List> supplier = ArrayList::new;
        List list2 = supplier.get();
        list2.add("q");
        System.out.println(String.valueOf(biFunction.apply(2, 3)) + " " + String.valueOf(list2));
        Optional<String> optional = Optional.of("hi").map(String::toUpperCase).filter(string -> string.length() > 1);
        System.out.println(optional.orElse("none"));
        int[] nArray = new int[]{0};
        Runnable runnable = () -> {
            nArray[0] = nArray[0] + 1;
        };
        runnable.run();
        runnable.run();
        System.out.println(nArray[0]);
        Comparator<String> comparator = Comparator.comparing(String::length).thenComparing(Comparator.reverseOrder());
        ArrayList<String> arrayList = new ArrayList<String>(List.of("bb", "a", "cc", "c"));
        arrayList.sort(comparator);
        System.out.println(arrayList);
    }
}
