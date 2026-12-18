Modify Bytecoder so that calculations on `int` and My program uses `long` for IDs, timestamps and hashes, and uses `byte`, `short`, `char` when reading binary data. After compiling, many of the printed values ​​were different from the JVM, and there were places where the program stopped completely instead of throwing an exception, which I caught. For example, `System.out.println(1L << 40)` must print to `1099511627776`, and `x / y` with `y` equal to 0 must throw `ArithmeticException` as on the JVM.

For users, `int` and `long` are normal Java primitive types, so `long` must be a true 64-bit signed integer and These are constants, arithmetic and bitwise operations, comparisons, conversions between numeric types (including to `byte`, `short`, This should also be true in the standard library classes that work with integers, for example `Long`, `Math`, `System.currentTimeMillis`, and `java.util.Random`.

When an `long` value crosses the boundary with JavaScript, for example the parameter or return value of an `native` method imported from the host, the JavaScript side receives and returns `BigInt` on both backends.

A program that only computes with integers must print exactly what it prints when run with `java`, even if the calculation throws an exception.
