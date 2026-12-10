# Exceptions raised while another one is being handled lose their `__context__`

(Local issue, written for this task. Not posted on GitHub.)

## What I am doing

I port Python code that relies on implicit exception chaining to Brython: error
reports built with `traceback.format_exc()`, retry helpers that inspect
`exc.__context__`, context managers whose `__exit__` cleans up and may fail, and
generators driven with `throw()`/`close()`. Under CPython the exception being
handled is attached as `__context__` to whatever is raised next, and
`sys.exception()` always names the innermost handler that is running. Under
Brython the chain is lost in most places, so my reports drop the original error.

## Small example

```python
def cleanup():
    raise ValueError("cleanup failed")

try:
    {}["missing"]
except KeyError:
    try:
        cleanup()
    except ValueError as e:
        print(repr(e.__context__))
```

CPython 3.15 prints `KeyError('missing')`. Brython (master 39de706) prints `None`:
only a `raise` statement written directly in the same function's `except` block
gets a context. Many other cases differ too (checked with a small Node runner on
the checkout, see `TASK.md`):

- `1 + 'a'`, `int('x')`, `[][1]`, `None.foo`, an undefined name, `{}['x']`
  inside an `except` block: no `__context__`;
- a function, lambda, comprehension, generator expression, class body, property
  getter or `__init__` that raises while the caller is handling an exception:
  no `__context__`;
- `__exit__` raising while the `with` body's exception is being handled; a
  `finally` block raising while an exception propagates: no `__context__`, and
  `sys.exception()` inside such a `finally` is `None`;
- after a nested `try`/`except` inside a handler ends, `sys.exc_info()` is
  `(None, None, None)` and a bare `raise` fails with
  `RuntimeError: No active exception to reraise`;
- a generator raising when resumed from a handler; a generator suspended inside
  its own handler sees the caller's exception instead of its own when resumed;
- `gen.close()` on a generator whose `finally` raises reports
  `RuntimeError: generator ignored GeneratorExit` instead of the raised
  exception (whose context should be the `GeneratorExit`);
- `exec()`/`eval()` code raising inside a handler: no `__context__`;
- an uncaught exception's printed traceback never shows the chained
  exceptions ("During handling of the above exception, another exception
  occurred:"), even when `__context__` is set.

## Expected behaviour

The same as CPython 3.15, whose rules are documented in the language reference
(`raise` statement: "the previous exception is attached as the new exception's
`__context__`") and in `sys.exception()`'s documentation. Brython targets
CPython 3.15 (`sys.version_info[:2] == (3, 15)`) and already models the three
attributes (`__context__`, `__cause__`, `__suppress_context__`), the
`traceback` module already prints chains, and commit 07ba6186b (2018) set these
attributes "to be completed".
