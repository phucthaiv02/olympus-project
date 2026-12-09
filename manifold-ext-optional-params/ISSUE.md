# Optional parameters and named arguments don't work with extension methods

I'm using manifold-params together with manifold-ext. Optional parameters work fine on ordinary methods, but as soon as I put a default value on a parameter of an extension method the method disappears from the extended type.

## Example

```java
package extensions.abc.Foo;

@Extension
public class FooExt {
  public static String test(@This Foo foo, String bar = "", String foobar) {
    return bar + foobar;
  }

  public static String wrap(@This Foo foo, String prefix = "<", String suffix = ">") {
    return prefix + foo + suffix;
  }
}
```

```java
Foo foo = new Foo();
foo.test(foobar: "x");            // cannot find symbol: method test(manifold_tuple_...)
foo.test(bar: "b", foobar: "x");  // cannot find symbol
foo.test("b", "x");               // cannot find symbol: method test(String,String)
foo.wrap();                       // cannot find symbol
```

Even the fully positional call does not compile: the extension class is fine on its own, but none of its methods with default values (and none of the overloads generated for them) show up on `Foo`. When `FooExt` is compiled in another module and used from a jar, the generated positional overloads lose `@This` (I get "Maybe missing '@This' to declare an instance extension method?" warnings on the extension class) and named arguments still don't resolve on `Foo`.

## Expected

The same rules as for ordinary methods with optional parameters:

- callers can omit optional arguments and pass named arguments in any order, after any positional ones;
- default values can refer to the receiver and to earlier parameters, e.g. `String text = foo.getName(), int width = text.length()`;
- the receiver expression is evaluated once;
- `@ThisClass` (static) extensions work the same way, e.g. `Foo.create(copies: 3)`;
- it works whether the extension class is in the same module or comes precompiled from another module;
- unknown parameter names, missing required arguments, positional-after-named and wrong argument types are compile errors at the call, like for ordinary methods.

Related: #663 (roadmap: optional parameters in extension methods), #692 (same example), and the todo in `ParamsProcessor` ("once optional params works w ext methods").
