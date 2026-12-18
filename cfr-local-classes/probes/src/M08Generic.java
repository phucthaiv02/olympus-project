import java.util.*;
public class M08Generic { static <T> List<T> rep(T t, int n) { class Acc { final List<T> items = new ArrayList<>(); void add(T x) { items.add(x); } } Acc acc = new Acc(); for (int i = 0; i < n; i++) acc.add(t); return acc.items; } public static void main(String[] a) { System.out.println(rep("x", 3) + " " + rep(1, 2)); } }
