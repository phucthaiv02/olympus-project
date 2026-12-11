import json,sys,re,glob
for r in sys.argv[1:]:
    b=f'{r}/{r}'
    e=json.load(open(f'{b}/eval-result.json',encoding='utf-8'))
    t=json.load(open(f'{b}/trajectory.json',encoding='utf-8'))
    u=t['final_metrics']['extra'].get('per_request_usage') or []
    w={}
    for x in u: k=x.get('window',0); w[k]=max(w.get(k,0),x['input_tokens']+x['output_tokens'])
    log=open(f'{b}/test-log.txt',encoding='utf-8',errors='replace').read()
    fails=sorted(set(re.findall(r'--- FAIL: (\S+)',log)))
    jn=open(f'{b}/junit-new.xml',encoding='utf-8').read(); jb=open(f'{b}/junit-baseline.xml',encoding='utf-8').read()
    def cnt(x):
        m=re.search(r'<testsuites[^>]*tests="(\d+)"[^>]*failures="(\d+)"',x) or re.search(r'tests="(\d+)".*?failures="(\d+)"',x,re.S)
        return m.groups() if m else None
    patch=open(f'{b}/solution-patch.patch',encoding='utf-8').read()
    files=re.findall(r'^diff --git a/(\S+)',patch,re.M)
    print('='*8,r,t['agent'].get('name'),e['verdict'])
    print('model?',t['agent'].get('model_name'),'| seq',sum(w.values()),w,'| compact',max(w)+1 if w else 0)
    print('baseline',cnt(jb),'new',cnt(jn),'fails',fails)
    print('stackRootOffsets->Program' if 'func (p Program) stackRootOffsets' in patch else 'stackRoot kept', '| ffi bridge touched' if any('call_bridge_ffi' in f for f in files) else '| ffi bridge NOT touched', '| test files edited:',[f for f in files if f.endswith('_test.go') and not f.startswith('test/') and 'union' not in f])
    print('SUMMARY:',e['summary'][:700])
    print('SECONDARY:',str(e['details'].get('secondary_factors'))[:500])
