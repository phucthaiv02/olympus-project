Add `freeze/2`, `frozen/2` and `dif/2` to the interpreter. For example, `freeze(X, write(woke)), X = 1.` must print `woke` and then succeed.

`freeze(Var, Goal)` defers Goal until Var is bound to a non-variable term, and calls Goal immediately if Var is already a non-variable term. In the meantime, Var is still a variable. Goal runs immediately after the unification that bound Var, before the next goal. This is true when the unification comes from `=/2`, from head unification of a user predicate, facts included, or within `\+`, `call/N`, `catch/3`, and `findall/3`. For example, with the fact `p(1).`, the query `freeze(X, write(w)), p(X), write(after).` prints `wafter`.

Deferred goals on the same variable run in the order they were added. When two variables that have deferred goals are unified with each other, no goal runs yet, and they run when the shared variable is bound. If the awakened goal fails, the variable binding fails. If it throws an exception, the exception propagates from the variable binding itself. Backtracking undoes the variable binding and also `freeze/2`s added after the choice point.

`frozen(Term, Goal)` unifies Goal with the conjunction of `freeze(V, G)`, each corresponding to a goal G that is postponed by `freeze/2` on variable V of Term. Variables are taken in the order of `term_variables/2` and goal in the order added. If there is no goal then Goal is `true`.

`dif(A, B)` fails immediately if `A == B`, and succeeds permanently if A and B cannot unify. In the remaining cases it succeeds, but is checked again whenever a variable in A or B is bound, or two variables in them are unified, and fails when A and B become identical. For example, `dif(X, Y), X = Y` fails and `dif(X, a), X = b` succeeds.

`copy_term/2` copies deferred goals to new variables, so that the original variable and the copied variable wake up independently of each other.
