Let's fix GopherJS so that run-time panics behave the same as when the program is built with the standard Go toolchain. My program uses `recover()` to turn these errors into `error` values, logs the error messages, and then continues running. For example, with `s := "abc"` and `i := 5`, the expression `s[i]` must panic right there.

When an operation causes a run-time error under the Go spec, the program must panic at that operation. The value returned by `recover()` must satisfy `runtime.Error`. Its `Error()` string must be identical to the string that the same program produces when run with `go run`.

I need this when reading, writing, or getting element addresses of strings, arrays, pointers to arrays, or slices using out-of-range indices, including negative indices and 64-bit indices. I also need it when slicing strings, arrays or slices, including three-index slicing expressions. I also need it when converting slices to arrays or to pointers to arrays. The same goes for shifts by a negative count, on both 32-bit and 64-bit integers.

For maps, this applies when writing to a nil map, and when using an unhashable value as the key of a map whose key type is an interface. For channels, it applies when closing a nil channel or a closed channel, and when sending into a closed channel, including in `select`. It also applies to failed type assertions, and to calling methods or retrieving method values from a nil interface. All of the above must also hold when the error happens inside a generic function.

After `recover()`, the rest of the program must print exactly what it prints when run with `go run`.
