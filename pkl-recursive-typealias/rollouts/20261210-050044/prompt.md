Allow a type alias to refer to itself when that reference is inside a type argument of a generic class such as `Listing`, `Mapping`, `List`, `Set`, `Map`, `Pair` or `Collection`. I want to describe JSON data using `typealias Json = Null|Boolean|Number|String|Listing<Json>|Mapping<String, Json>`. Then `x: Json = new Listing { new Mapping { ["a"] = 1 } }` must render normally.

The value must be type-checked at all depths. For example `x: Json = new Listing { new Listing { 1.ms } }` must fail with the usual type mismatch error for the inner `1.ms` element. It must not be accepted, hang, or overflow the stack. A `Mapping` or `Map` key of the wrong type deep inside a value must be reported the same way.

The recursion can also go through several aliases, including aliases in another imported module. For example, with `Foo = Int|List<Bar>`, `Bar = Set<Baz>` and `Baz = Map<String, Foo>`, any alias in the cycle can be used as a type. Generic aliases must also be able to recurse, for example `typealias Tree<T> = Pair<T, List<Tree<T>>>`. Then `Tree<Int>` checks that the value at every level is `Int`.

A recursive alias can be used anywhere a type can be used: property types, function parameter and return types, `is` and `as`. With `is`, the result is `false` if there is a value of the wrong type at any depth.

A cycle that does not go through any type argument must still fail with "Type alias definitions must not be cyclic." For example, `typealias A = String|A`, `typealias A = A?`, `typealias A = A(this != null)`, or two aliases that refer to each other only through a union or a nullable type. Each cycle must itself pass through a type argument, so `typealias A = Listing<B>` together with `typealias B = Int|B` is still an error.
