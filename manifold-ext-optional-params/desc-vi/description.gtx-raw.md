Let the extension method use optional parameters and named arguments, just like the regular manifold-params method.

An extension method (first parameter has `@This`, or `@ThisClass` with static extension) can declare default values ​​for the parameters following the receiver. For example, in class `FooExt` there is `@Extension`, we declare `public static String test(@This Foo foo, String bar = "", String foobar)`. Then both `new Foo().test(foobar: "x")` and `new Foo().test(bar: "b", foobar: "x")` must compile and run correctly as when calling `FooExt.test(foo, "", "x")` and `FooExt.test(foo, "b", "x")`.

The caller can omit any optional parameters. Named arguments are written in any order, and can come after positional arguments. When using only positional arguments, the arguments are assigned to the parameters exactly the same as for a method that usually has the same parameter list (not counting the receiver). The same is true for generic extension methods, which return `void` and primitive type parameters.

The default value is calculated at call time and can use receiver as well as the parameters preceding it, for example `String text = foo.getName(), int width = text.length()`. The receiver expression is evaluated exactly once per call.

All of the above must work when the class extension is compiled in the same module as the calling code, and also when it is already compiled in another module and used via jar.

The wrong call must report a compile error at that call, as with a regular method: the parameter name does not exist, a required parameter is missing, the positional argument comes after the named argument, or the argument is of the wrong type.
