"""Send 24 made-up leads and their outcomes to a running leadscore-agency."""
import json, sys, urllib.request
BASE = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:17220"
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "dev-token"
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
def post(path, body):
    req = urllib.request.Request(BASE + path, json.dumps(body).encode(),
        {"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"})
    return json.loads(opener.open(req, timeout=60).read())["data"]
# segment, source, title, employees, visits, pricing_views, replied, demo, timeline_days, won
ROWS = [
 ("north","referral","Chief Operating Officer",640,12,3,True,True,30,True),
 ("north","referral","Head of Sales",210,8,2,True,True,60,True),
 ("north","web","Sales Manager",95,6,1,True,False,90,True),
 ("north","web","Director of Operations",320,16,4,True,True,45,True),
 ("north","referral","Founder",40,5,1,False,True,30,False),
 ("north","web","Analyst",75,3,0,False,False,None,False),
 ("north","event","VP Marketing",150,7,2,True,False,120,True),
 ("north","web","Owner",8,2,0,False,False,None,False),
 ("north","referral","Operations Manager",60,9,1,True,True,90,True),
 ("north","web","Intern",500,1,0,False,False,400,False),
 ("north","event","Sales Lead",130,4,1,False,False,None,False),
 ("north","referral","Chief Executive Officer",25,10,3,True,True,20,True),
 ("south","cold_list","Chief Operating Officer",580,11,3,True,True,30,True),
 ("south","cold_list","Head of Sales",190,9,2,True,True,60,True),
 ("south","cold_list","Sales Manager",8,6,1,True,False,90,True),
 ("south","event","Director of Operations",7,15,4,True,True,45,True),
 ("south","cold_list","Founder",6,5,1,False,True,30,False),
 ("south","cold_list","Analyst",9,3,0,False,False,None,False),
 ("south","cold_list","VP Marketing",140,7,2,True,False,120,True),
 ("south","event","Owner",5,2,0,False,False,None,False),
 ("south","cold_list","Operations Manager",9,8,1,True,True,90,True),
 ("south","cold_list","Intern",450,1,0,False,False,400,False),
 ("south","cold_list","Sales Lead",8,4,1,False,False,None,False),
 ("south","cold_list","Chief Executive Officer",4,10,3,True,True,20,True),
]
for i, (seg, src, title, emp, visits, pv, rep, demo, tl, won) in enumerate(ROWS, 1):
    body = {"name": "Lead %02d" % i, "company": "Company %02d" % i, "email": "lead%02d@example.com" % i,
            "segment": seg, "source": src, "title": title, "employees": emp, "visits": visits,
            "pricing_views": pv, "replied": rep, "demo_requested": demo, "explain": False}
    if tl is not None:
        body["timeline_days"] = tl
    lead = post("/api/v1/leads", body)
    post("/api/v1/outcome", {"id": lead["id"], "won": won})
    print(lead["id"], seg, src, lead["score"], lead["grade"], "won" if won else "lost")
