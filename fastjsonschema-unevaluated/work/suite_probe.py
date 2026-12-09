import sys, json, copy, os
repo = sys.argv[1]
sys.path.insert(0, repo)
sys.path.insert(0, os.path.join(repo, 'tests', 'json_schema'))
os.chdir(repo)
import fastjsonschema
from fastjsonschema import JsonSchemaValueException, JsonSchemaValuesException, compile, compile_to_code
from utils import SCHEMA_HANDLERS
bad = 0; total = 0
for f in ['unevaluatedItems.json','unevaluatedProperties.json']:
    for g in json.load(open('JSON-Schema-Test-Suite/tests/draft2019-09/'+f)):
        schema = copy.deepcopy(g['schema'])
        if isinstance(schema, dict): schema.setdefault('$schema','http://json-schema.org/draft-2019-09/schema')
        for ff in (True, False):
          for mode in ('compile','code'):
            try:
                if mode == 'compile':
                    v = compile(schema, handlers=SCHEMA_HANDLERS, fast_fail=ff)
                else:
                    code = compile_to_code(schema, handlers=SCHEMA_HANDLERS, fast_fail=ff)
                    ns = {}; exec(code, ns)
                    v = ns[[k for k in ns if k.startswith('validate')][0]] if 'validate' not in ns else ns['validate']
            except Exception as e:
                print('GENERR', f, g['description'], ff, mode, repr(e)); bad += 1; continue
            for t in g['tests']:
                total += 1
                try:
                    v(copy.deepcopy(t['data'])); ok = True
                except (JsonSchemaValueException, JsonSchemaValuesException): ok = False
                except Exception as e:
                    ok = 'ERR ' + repr(e)
                if ok != t['valid']:
                    bad += 1
                    print('BAD', f, '|', g['description'], '|', t['description'], 'ff=', ff, mode, 'got', ok)
print('bad', bad, 'of', total)
