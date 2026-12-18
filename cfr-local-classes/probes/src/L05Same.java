public class L05Same {
  static String a() { class Item { String n() { return "a-item"; } } return new Item().n(); }
  static String b() { class Item { String n() { return "b-item"; } } return new Item().n(); }
  static class Item { String n() { return "member-item"; } }
  static String c() { String r = new Item().n(); class Item { String n() { return "c-local"; } } return r + new Item().n(); }
  public static void main(String[] x) { System.out.println(a() + b() + c() + new Item().n()); }
}
