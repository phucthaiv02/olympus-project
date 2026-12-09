import sys, json, glob, hashlib
repo = sys.argv[1]
sys.path.insert(0, repo)
from fastjsonschema import RefResolver
from fastjsonschema.draft2019 import CodeGeneratorDraft2019
def no_net(uri): raise ValueError('no network')
out = {}
suite = sys.argv[2]
for f in sorted(glob.glob(suite + '/tests/*/*.json')):
    for i, g in enumerate(json.load(open(f, encoding='utf-8'))):
        s = g['schema']
        if 'unevaluated' in json.dumps(s): continue
        try:
            r = RefResolver.from_schema(s, handlers={'http': no_net, 'https': no_net}, store={})
            code = CodeGeneratorDraft2019(s, resolver=r).func_code
        except Exception as e:
            code = 'ERR ' + type(e).__name__
        out[f.replace(suite,'') + str(i)] = hashlib.md5(code.encode()).hexdigest()
json.dump(out, sys.stdout, indent=0, sort_keys=True)
