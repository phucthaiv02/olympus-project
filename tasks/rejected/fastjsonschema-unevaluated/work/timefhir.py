import sys, time, json
sys.path.insert(0, sys.argv[1])
from fastjsonschema import compile
s = json.load(open(sys.argv[2], encoding='utf-8'))
from fastjsonschema import _factory
t = time.perf_counter(); _, g = _factory(s, {}); code = g.func_code; t1 = time.perf_counter()
print(sys.argv[1], 'gen %.1fs' % (t1 - t), len(code))
