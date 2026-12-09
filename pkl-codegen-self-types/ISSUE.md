# Java and Kotlin code generators fail on `this` and `module` types

Pkl recently added `this` as a self type (and `module` was already a self type for modules), so I started using it in my schemas, for example to model trees where children have the same class as their parent:

```pkl
module my.nodes

abstract class Base {
  id: String
  parent: this?
}

open class Node extends Base {
  children: List<this>
}

class Leaf extends Node {
  weight: Int
}

root: Leaf
anyNode: Node
```

The schema evaluates fine, and Pkl checks that a `Leaf`'s `parent` and `children` are `Leaf`s. But as soon as I run `pkl-codegen-java` or `pkl-codegen-kotlin` on it, code generation aborts:

```
Pkl `this` types are not supported by the Java code generator.
```

(and the same for Kotlin, and for a module property typed `module`). So any schema that uses self types cannot be consumed from Java or Kotlin at all.

## Expected

Self types should map to the usual Java/Kotlin self-type idiom, which the generator source even mentions in a TODO (`class Foo<T extends Foo<T>>`):

- In a class that cannot be subclassed (a non-open class, or a non-open module), `this` (and `module`) is simply that class's generated type.
- An `open` or `abstract` class (or module) whose properties use `this`, or which inherits such properties, gets one type parameter bounded by itself: `class Node<T extends Node<T>>` in Java, `open class Node<T : Node<T>>` in Kotlin. Its `this` properties have type `T`.
- A subclass passes its own type: a final subclass binds it (`Leaf extends Node<Leaf>`, so `Leaf`'s inherited `parent` is a `Leaf`), an open subclass forwards its own type parameter (`Node<T extends Node<T>> extends Base<T>`).
- Anywhere else such a class is referenced as a type (`anyNode: Node`, `List<Node>`), it is used with a wildcard (`Node<?>` / `Node<*>`).
- `this` works inside nullable types and type arguments (`this?`, `List<this>`, `Mapping<String, this>`).
- The generated code compiles, and `pkl-config-java` / `pkl-config-kotlin` can decode values into it, including values held by properties whose type is one of these generic classes.

## Why this is the expected behaviour

The Pkl language reference describes `module` as a self type that refers to the extending module in the context of that module, and `this` was added with the same meaning for classes. The F-bounded type parameter is the standard way to express exactly this in Java and Kotlin, and it keeps the existing generator conventions (final classes for non-open Pkl classes, `with`/`copy` methods returning the class's own type, wildcards for open classes in type arguments).
