import json, sys, os
base = sys.argv[1]
for f in ['unevaluatedItems.json','unevaluatedProperties.json']:
    d=json.load(open(os.path.join(base,f)))
    print('==',f,len(d))
    for g in d:
        s=json.dumps(g['schema'])
        flags=[k for k in ['$recursiveRef','$recursiveAnchor','$anchor','$defs','$id','prefixItems','$ref','dependentSchemas','contains','if','not','oneOf','anyOf','allOf','additionalItems','patternProperties','additionalProperties'] if '"'+k+'"' in s]
        print(' -',g['description'],'|',len(g['tests']),'valid',sum(t['valid'] for t in g['tests']),'|',flags)
