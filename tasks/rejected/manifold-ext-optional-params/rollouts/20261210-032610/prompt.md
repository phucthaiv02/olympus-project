Make extension methods support optional parameters and named arguments, the same way ordinary methods do with manifold-params.

An extension method (first parameter has `@This`, or `@ThisClass` for a static extension) can declare default values for the parameters following the receiver. For example, an `@Extension` class `FooExt` declares `public static String test(@This Foo foo, String bar = "", String foobar)`. Then both `new Foo().test(foobar: "x")` and `new Foo().test(bar: "b", foobar: "x")` must compile and behave like the calls `FooExt.test(foo, "", "x")` and `FooExt.test(foo, "b", "x")`.

The caller can omit any of the optional parameters. Named arguments are written in any order, and can come after positional arguments. When using only positional arguments, the arguments are assigned to the parameters exactly the same as for an ordinary method with the same parameter list (not counting the receiver). This also holds for generic extension methods, methods returning `void`, and parameters of primitive types.

The default value is calculated at call time and can use the receiver as well as the parameters preceding it, for example `String text = foo.getName(), int width = text.length()`. The receiver expression is evaluated exactly once per call.

All of the above must work when the extension class is compiled in the same module as the calling code, and also when it is already compiled in another module and used via jar.

An invalid call must report a compile error at that call, as with an ordinary method: a parameter name that does not exist, a missing required argument, a positional argument after a named argument, or an argument of the wrong type.
