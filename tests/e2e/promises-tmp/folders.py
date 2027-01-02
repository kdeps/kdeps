import imaplib,sys,email
sys.path.insert(0,__file__.rsplit('/',1)[0]);import seed
exp={s:l for l,_,s,_ in seed.M}
c=imaplib.IMAP4("localhost",3143);c.login("me@example.com","none");ok=n=0
for x in c.list()[1]:
    name=x.decode().split(' "." ')[-1].strip('"');c.select('"%s"'%name,readonly=True)
    for u in c.search(None,"ALL")[1][0].split():
        m=email.message_from_bytes(c.fetch(u,"(BODY.PEEK[HEADER])")[1][0][1]);e=exp.get(m["Subject"]);n+=1;good=(name.upper()==(e or "").upper());ok+=good
        print("%-12s %-50s %s"%(name,m["Subject"],"" if good else "WRONG, expected "+str(e)))
print("%d of %d right"%(ok,n))
