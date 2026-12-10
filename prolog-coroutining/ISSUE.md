# Support coroutining: freeze/2, frozen/2 and dif/2

I embed ichiban/prolog in a Go service and port rule sets written for SWI/Scryer/SICStus. They rely on delayed goals (`freeze/2`, `dif/2`), which this interpreter does not have:

    ?- freeze(X, write(woke)), X = 1.
    current:  error(existence_error(procedure, freeze/2), freeze/2)
    expected: prints "woke", then succeeds

    ?- dif(X, a), X = a.
    current:  existence_error(procedure, dif/2)
    expected: fails

The repo already expects this feature. The length/2 conformance tests in `interpreter_test.go` are commented out because "This library doesn't implement freeze/2", and write_term test 28 is disabled for the same reason. `Length` in `engine/builtin.go` and the `// attributes?` placeholder in `engine/env.go` both say attributed variables are missing "yet".

What I would like:

- `freeze(Var, Goal)`: if Var is not a variable, call Goal now; otherwise delay Goal until Var is bound to a non-variable term (Var stays a variable meanwhile). The delayed goal runs right after the unification that binds Var, before the next goal, including head unification of facts and inside `\+`, `call/N`, `catch/3`, `findall/3`. Goals on one variable run in FIFO order. Aliasing two frozen variables wakes nothing; goals of both run when the shared variable is bound. A failing woken goal fails the binding; an exception propagates from it. Backtracking undoes the binding and later freezes.
- `frozen(Term, Goal)`: Goal is the conjunction of `freeze(V, G)` for each variable of Term (`term_variables/2` order) and each goal still delayed on it (registration order), or `true`.
- `dif(A, B)`: fails at once if `A == B`, succeeds for good if they cannot unify, otherwise re-checks whenever a variable in A or B is bound or aliased.
- `copy_term/2` copies delayed goals onto the fresh variables.
- Programs that do not use these predicates must not change.
