import smtplib,sys
from email.message import EmailMessage
M=[
("Bills","Vattenfall <service@vattenfall.example>","Your invoice for December","Dear customer,\n\nYour invoice of 84.20 euros is ready. We collect the amount on 15 January from your account ending in 4411.\n\nRegards,\nVattenfall"),
("Bills","City Dental <desk@citydental.example>","Reminder: payment overdue","We have not yet received your payment of 120 euros for the treatment of 3 November. Please pay within 7 days."),
("Bills","Apple <no_reply@email.apple.example>","Your receipt from Apple","Receipt\nApple ID: jo@example.com\niCloud+ 200 GB (monthly) 2.99\nTotal 2.99"),
("Bills","Ben the plumber <ben@pipes.example>","Repair of 12 December","Hi Jo,\n\nThe tap is fixed. Attached is the invoice, 95 euros. Could you transfer it this week?\n\nBen"),
("Bills","Netflix <info@netflix.example>","We could not process your payment","Update your payment details to keep watching. Your last payment of 13.99 failed."),
("Newsletters","Zalando <news@zalando.example>","Sale: up to 70% off winter coats","Only this weekend. Shop now and get free delivery.\n\nYou get this email because you subscribed. Unsubscribe"),
("Newsletters","The Morning Brief <brief@news.example>","Markets rally, and a new space station","Good morning. Here are the five stories of today. 1. Markets...\n\nUnsubscribe | View in browser"),
("Newsletters","Duolingo <hello@duolingo.example>","Your 3-day streak is in danger!","Do a lesson now to keep it. Get 50% off Super this week."),
("Newsletters","Garden Club <club@garden.example>","January newsletter: pruning roses","Dear members, in this month's newsletter: how to prune roses, the seed swap, and a recipe for soup."),
("Newsletters","LinkedIn <messages@linkedin.example>","5 jobs that match your profile","See the jobs we picked for you this week. Manage your notifications."),
("Travel","KLM <noreply@klm.example>","Your booking confirmation AMS-LIS","Booking code X7K2PQ. Flight KL1693, 14 March, departure 09:35 from Amsterdam, arrival 11:40 in Lisbon."),
("Travel","Booking.com <noreply@booking.example>","Your reservation at Hotel Alfama is confirmed","Check-in: 14 March from 15:00. Check-out: 18 March. Free cancellation until 7 March."),
("Travel","NS International <tickets@ns.example>","Your e-tickets to Paris","Here are your tickets for the Eurostar of 2 February, 08:17 from Rotterdam, coach 5, seat 41."),
("Travel","KLM <noreply@klm.example>","Change of your flight KL1693","The departure time of your flight on 14 March has changed to 10:20."),
("Inbox","Ann de Vries <ann@example.com>","Lunch on Friday?","Hi Jo,\n\nDo you have time for lunch on Friday? The place near the station is open again.\n\nAnn"),
("Inbox","Mum <mum@example.com>","Photos","Lovely photos of the children, thank you! Shall I bring the cake on Sunday?"),
("Inbox","Peter Jansen <peter@work.example>","Notes for the meeting of Monday","Jo, can you look at my notes before Monday? I am not sure about point 3."),
("Inbox","Primary school De Linde <office@delinde.example>","Parent evening on 21 January","Dear parents, the parent evening of group 5 is on 21 January at 19:30. Please tell us if you come."),
("Inbox","GitHub <noreply@github.example>","Your login code","Your code is 493 221. It works for 10 minutes."),
("Inbox","Dr. Smit <praktijk@smit.example>","Your appointment","Your appointment is on 9 January at 10:15. Please call us if you cannot come."),
]
if __name__=="__main__":
    s=smtplib.SMTP("localhost",3025)
    for i,(l,f,sub,t) in enumerate(M):
        m=EmailMessage();m["From"]=f;m["To"]="me@example.com";m["Subject"]=sub;m["Message-ID"]="<m%d@example.com>"%i
        m["Date"]="Fri, 01 Jan 2027 10:%02d:00 +0000"%i;m.set_content(t);s.send_message(m)
