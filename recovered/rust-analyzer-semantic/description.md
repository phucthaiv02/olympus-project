Add semantic tokens for every name in Rust code.

Each name is assigned a token type provided by rust-analyzer, both when the editor requests the entire file and when requesting a range of the file. Among rust-analyzer's modifiers, only `declaration`, `mutable`, `reference`, `consuming`, `callable`, `unsafe`, and `static` are reported, alongside the existing `documentation`, and `readonly` is no longer used. It is possible to use rust-analyzer already installed in the environment for comparison.

Doc comments and format strings keep their current coloring with rust-analyzer's type names, so `{name}` stays a `variable` even for a parameter, and a const or a type in a doc example becomes `const` or `typeAlias`.

Only names have associated tokens; therefore, the `!` symbol in a macro invocation, keywords such as `crate` and `super`, and the body of a `macro_rules!` definition do not have tokens. Names within attributes are also outside the scope of this task.
