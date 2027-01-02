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
("Bills","T-Mobile <rekening@tmobile.example>","Uw factuur van januari","Beste klant, uw factuur van 32,50 euro staat klaar. We schrijven het bedrag op 28 januari af."),
("Bills","PayPal <service@paypal.example>","You sent a payment of 45.00 EUR","You paid 45.00 EUR to Bike Shop Utrecht. Transaction ID 8XJ2."),
("Bills","City of Utrecht <tax@utrecht.example>","Property tax 2027","Your assessment for the property tax is 412 euros. Pay before 31 March, or in ten parts."),
("Bills","Amazon <orders@amazon.example>","Your order of headphones: receipt","Order total: 59.99. Your invoice is attached."),
("Bills","Gym Fit <admin@gymfit.example>","Your membership fee could not be collected","We could not collect 29 euros. Please transfer the amount."),
("Newsletters","Medium Daily Digest <digest@medium.example>","Why I quit coffee, and 9 more stories","Stories for you. Unsubscribe from this list."),
("Newsletters","IKEA Family <family@ikea.example>","New: 20% off all wardrobes this month","Members save 20%. See the offers in your store."),
("Newsletters","Spotify <no-reply@spotify.example>","Try Premium free for 3 months","Listen with no ads. The offer ends on Sunday."),
("Newsletters","Booking.com <deals@booking.example>","Weekend deals: save up to 30% in Berlin","Find your next stay. Unsubscribe."),
("Newsletters","Museum Friends <nieuws@museum.example>","New exhibition opens in February","Our newsletter for February: a new exhibition, lectures and a tour for members."),
("Travel","easyJet <bookings@easyjet.example>","Booking EZ92KD: check in now","Check in for your flight to Milan on 20 January. Your seat is 12A."),
("Travel","Airbnb <automated@airbnb.example>","Reservation confirmed: Casa Verde, Porto","You stay from 5 to 8 May. Your host is Ines. Check-in after 16:00."),
("Travel","Deutsche Bahn <bahn@db.example>","Your ticket to Cologne","Your ticket for ICE 225 on 9 February at 10:38 is attached."),
("Travel","Hertz <res@hertz.example>","Your car rental in Lisbon","Pick up your car on 14 March at 12:00 at the airport. Confirmation H8812."),
("Inbox","Lisa <lisa@example.com>","Re: birthday party","Great, we come at 4! Do the kids need swimming clothes?"),
("Inbox","Landlord Bakker <bakker@home.example>","Visit on Tuesday","Hello Jo, I want to look at the boiler on Tuesday morning. Is that possible?"),
("Inbox","HR <hr@work.example>","Your contract: please sign","Dear Jo, your new contract is ready. Please sign it before Friday."),
("Inbox","Bank <secure@bank.example>","New login on your account","We saw a new login from Chrome on Windows. Was this you?"),
("Inbox","Omar <omar@example.com>","Trip to Rome?","Hi! We think about going to Rome in June. Do you want to come with us?"),
("Inbox","Library <info@library.example>","Your book is ready","The book that you reserved is ready. You can get it until 12 January."),
]
if __name__=="__main__":
    s=smtplib.SMTP("127.0.0.1",3025,local_hostname="localhost")
    for i,(l,f,sub,t) in enumerate(M):
        m=EmailMessage();m["From"]=f;m["To"]="me@example.com";m["Subject"]=sub;m["Message-ID"]="<m%d@example.com>"%i
        m["Date"]="Fri, 01 Jan 2027 %02d:%02d:00 +0000"%(8+i//60,i%60);m.set_content(t);s.send_message(m)
