import json,sys
r=sys.argv[1]; d=json.load(open(f'{r}/{r}/trajectory.json',encoding='utf-8'))
out=open(f'{r}/trajectory.txt','w',encoding='utf-8')
n=0
for s in d['steps']:
    out.write(f"\n######## STEP {s['step_id']} {s['source']} {s.get('timestamp')}\n")
    if s.get('message'): out.write("MESSAGE:\n"+s['message']+"\n")
    if s.get('reasoning_content'): out.write("REASONING:\n"+str(s['reasoning_content'])+"\n")
    obs=s.get('observation') or {}
    res={}
    for o in (obs.get('results') or []):
        res[o.get('source_call_id')]=o.get('content')
    for tc in s.get('tool_calls') or []:
        n+=1
        a=tc.get('arguments'); a=a if isinstance(a,str) else json.dumps(a,ensure_ascii=False)
        out.write(f"\n--- CALL {n} {tc.get('function_name')} {tc.get('tool_call_id')}\n{a}\n")
        c=res.get(tc.get('tool_call_id'))
        if c is not None:
            c=c if isinstance(c,str) else json.dumps(c,ensure_ascii=False)
            out.write(f"--- OUT ({len(c)} chars)\n{c[:4000]}\n")
print(r,n)
