Add `freeze/2`, `frozen/2` and `dif/2` to the interpreter. For example, `freeze(X, write(woke)), X = 1.` must print `woke` and then succeed.

I need `freeze(Var, Goal)` to defer Goal until Var is attached to a non-variable term, and call Goal immediately if Var is already a non-variable term. In the meantime, Var is still a variable. Goal runs immediately after the Var-affiliated fusion spell, before the next goal. This is true when the union comes from `=/2`, from the beginning of the clause of a user predicate including fact, or within `\+`, `call/N`, `catch/3`, and `findall/3`. For example, with fact `p(1).`, sentence `freeze(X, write(w)), p(X), write(after).` prints `wafter`.

Deferred goals on the same variable run in the order they were added. When two variables that have deferred goals are merged together, neither goal is running yet, and they run when the common variable is attached. If the awakened goal fails, the variable binding fails. If it throws an exception, the exception propagates from the variable binding itself. Backtracking undoes the variable binding and also `freeze/2`s added after the selection point.

`frozen(Term, Goal)` for Goal is the union of `freeze(V, G)`, each corresponding to a goal G that is postponed by `freeze/2` on variable V of Term. Variables get in the order of `term_variables/2` and goal in the order added. If there is no goal then Goal is `true`.

`dif(A, B)` fails immediately if `A == B`, and succeeds permanently if A and B cannot merge. In the remaining cases it succeeds, but is retested every time a variable in A or B is merged, or two variables in them are merged, and fails when A and B become identical. For example, `dif(X, Y), X = Y` fails and `dif(X, a), X = b` succeeds.

`copy_term/2` copies deferred goals to new variables, so that the original variable and the copied variable wake up independently of each other.
