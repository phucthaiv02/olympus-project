Allows a type alias to refer to itself, when that reference is in the type argument of a generic class such as `Listing`, `Mapping`, `List`, `Set`, `Map`, `Pair` or `Collection`. I want to describe JSON data using `typealias Json = Null|Boolean|Number|String|Listing<Json>|Mapping<String, Json>`. Then `x: Json = new Listing { new Mapping { ["a"] = 1 } }` must render normally.

The value must be type-checked at all depths. For example `x: Json = new Listing { new Listing { 1.ms } }` must fail with the usual type mismatch error for the internal `1.ms` element. It must not accept a value, must not be suspended, and must not overflow the stack. A key with the wrong type of `Mapping` or `Map` at the deep level will also receive the same error.

The recursion can also traverse multiple aliases, including aliases in another imported module. For example, with `Foo = Int|List<Bar>`, `Bar = Set<Baz>` and `Baz = Map<String, Foo>`, any alias in the round can be used as a type. Generic Alias ​​must also be recursive, for example `typealias Tree<T> = Pair<T, List<Tree<T>>>`. Then `Tree<Int>` checks that the value at every layer is `Int`.

Recursive Alias ​​can be used anywhere a type is used: property types, parameter types and function return types, `is` and `as`. With `is`, the result is `false` if there is a value of the wrong type at any depth.

A loop that does not go through any type arguments will still result in an error "Type alias definitions must not be cyclic.". For example, `typealias A = String|A`, `typealias A = A?`, `typealias A = A(this != null)`, or two aliases refer to each other only via union or nullability. Each loop must pass a type argument. So `typealias A = Listing<B>` along with `typealias B = Int|B` are still errors.
