# readme.py NAME DIR: types the commands of the README of an installed package, as they stand
import re,sys,subprocess,time,os
name,cwd=sys.argv[1:3]
home=os.path.expanduser('~/.kdeps/agents/'+name)
t=open(home+'/README.md').read()
t=t[t.index('## Run it'):]
n=0
for b in re.findall(r'```bash\n(.*?)```',t,re.S):
    if re.search(r'kdeps (run|install|test|validate)|xoxb|JIRA_URL|STATUS_CRON',b) : print('-- not typed:',b.split('\n')[0][:80]); continue
    n+=1; s=time.time()
    print('\n$ '+b.strip()[:700],flush=True)
    r=subprocess.run(['bash','-c',b],cwd=cwd,env=dict(os.environ,KDEPS_API_AUTH_TOKEN='dev-token'),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=3000)
    o=re.sub(r'.*% Total[\s\S]*?\n(?=\{|$)','',r.stdout.decode(errors='replace'))
    print('[%d s, exit %d] %s'%(time.time()-s,r.returncode,o[-2600:] if len(o)>2600 else o),flush=True)
