# Phân tích rollout

Nguồn: `C:/Users/Tes/Desktop/ADK/olympus/brython-exception-context/rollouts/20261210-135135/stream.jsonl`

## Con số

- Sequence length: **247547** (ngưỡng 500000); cửa sổ: [247547]; compact 0
- 142 tool call, 141 request; context theo tiến độ: 10%: 82K, 25%: 127K, 50%: 185K, 75%: 218K, 100%: 248K
- Loại việc: run 77, edit 57, read 3, search 2, build 1, git 1, other 1
- Lần sửa đầu tiên: call 8 (6% tiến độ)
- Chạy test 0 lần, 0 lần có lỗi; lần cuối không có

## Diễn tiến

1. calls 1-17: run 10, edit 6, search 1; sửa /tmp/t/cmp.sh, /tmp/t/a1.py, /tmp/t/a2.py, /tmp/t/a3.py
2. calls 18-35: edit 13, run 5; sửa ast_to_js.js, /tmp/t/builtin_modules.js, py_generator.js, /tmp/t/ast_to_js.js
3. calls 36-53: run 11, edit 6, build 1; sửa /tmp/t/py_exceptions.js, /tmp/t/b2.py, /tmp/t/ast_to_js.js, py_exceptions.js
4. calls 54-71: run 11, edit 7; sửa /tmp/t/py_exceptions.js, /tmp/t/b3.py, /tmp/t/b4.py, py_utils.js
5. calls 72-88: run 9, edit 6, search 1; sửa /tmp/t/c5.py, /tmp/t/c6.py, /tmp/t/c7.py, /tmp/t/c8.py
6. calls 89-106: run 9, edit 5, read 3; sửa /tmp/t/d2.py, /tmp/t/f1.py, /tmp/t/f2.py, /tmp/t/f3.py
7. calls 107-124: run 11, edit 7; sửa /tmp/t/ast_to_js.js, /tmp/t/py_exceptions.js, /tmp/t/e3.py, /tmp/t/e4.py
8. calls 125-142: run 11, edit 7; sửa /tmp/t/fuzz.py, /tmp/t/fzrun2.sh, /tmp/t/builtin_modules.js, /tmp/t/g1.py

## File agent sửa (4)

- py_exceptions.js (8)
- ast_to_js.js (3)
- py_generator.js (1)
- py_utils.js (1)
- ngoài repo: /tmp/t/cmp.sh, /tmp/t/a1.py, /tmp/t/a2.py, /tmp/t/a3.py, /tmp/t/a4.py, /tmp/t/a5.py, /tmp/t/e1.py, /tmp/t/builtin_modules.js, /tmp/t/ast_to_js.js, /tmp/t/py_generator.js, /tmp/t/py_exceptions.js, /tmp/t/e2.py, /tmp/t/b2.py, /tmp/t/b3.py, /tmp/t/b4.py, /tmp/t/py_utils.js, /tmp/t/c1.py, /tmp/t/c2.py, /tmp/t/c3.py, /tmp/t/c4.py, /tmp/t/c5.py, /tmp/t/c6.py, /tmp/t/c7.py, /tmp/t/c8.py, /tmp/t/d1.py, /tmp/t/mk.py, /tmp/t/runall.sh, /tmp/t/d2.py, /tmp/t/f1.py, /tmp/t/f2.py, /tmp/t/f3.py, /tmp/t/f4.py, /tmp/t/fuzz.py, /tmp/t/fzrun.sh, /tmp/t/e3.py, /tmp/t/e4.py, /tmp/t/bench.py, /tmp/t/fzrun2.sh, /tmp/t/g1.py, /tmp/t/h1.py, /tmp/t/e5.py

## Môi trường

- cd /app/www/tests; brython-run test_exceptions.py 2>&1 | tail -5; ls /app/www/sr: ModuleNotFoundError
- cd /tmp/t; for f in new_test_exceptions.py.out new_test_generators.py.out new_te: ModuleNotFoundError
- cd /tmp/t; tail -5 old_test_generators.py.out; echo; tail -5 new_test_generators: ModuleNotFoundError

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
Exception chaining and the handled-exception state now match CPython 3.15 on everything I tested. I didn't rebuild `brython.js` or `brython.min.js`; `brython-run` reads the sources in `www/src`.

I checked it by comparing `brython-run` against `python3.15` on hand-written programs and on about 400 randomly generated ones. Those programs cover nested handlers, `finally`, `with`, generators, `yield from`, `except*` and uncaught tracebacks. The last fuzz batches showed no differences in stdout.

## What changed
- **Handled-exception state** (`py_exceptions.js`, `builtin_modules.js`, `py_generator.js`): the per-frame `$current_exception` is replaced by a stack of states like CPython's. A handler sets and restores the entry on top of that stack. Each generator has its own entry, pushed when it 
```

## Tín hiệu

- SHORT: sequence length 247547 < 500000 (50% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào

