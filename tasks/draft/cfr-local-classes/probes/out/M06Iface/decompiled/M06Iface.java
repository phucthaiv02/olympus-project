/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class M06Iface {
    static String f(int n) {
        static interface Shape {
            public double area();

            default public String d() {
                return "A=" + this.area();
            }
        }
        static enum Kind implements Shape
        {
            SQ{

                @Override
                public double area() {
                    return 4.0;
                }
            }
            ,
            CI{

                @Override
                public double area() {
                    return 3.14;
                }
            };

        }
        record Rect(double w, double h) implements Shape
        {
            @Override
            public double area() {
                return this.w * this.h;
            }
        }
        Shape[] shapeArray = new Shape[]{Kind.SQ, Kind.CI, new Rect(n, 2.0)};
        StringBuilder stringBuilder = new StringBuilder();
        for (Shape shape : shapeArray) {
            stringBuilder.append(shape.d()).append(' ');
        }
        return stringBuilder.toString() + Kind.valueOf("CI").ordinal();
    }

    public static void main(String[] stringArray) {
        System.out.println(M06Iface.f(3));
    }
}
