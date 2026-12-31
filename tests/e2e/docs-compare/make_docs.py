"""Writes the handbook of the comparison. make_docs.py DIR small|large"""
import os, sys
out, size = sys.argv[1], sys.argv[2]
os.makedirs(out, exist_ok=True)
small = {
 "office": "# Office\n\nThe office is at 12 Canal Street, on the third floor.\n\nThe wifi network for guests is `harbor-guest`. The wifi password is `green-anchor-77`.\n\nThe front door opens at 07:30 and locks at 20:00 on working days. After 20:00 you need the night code, which the office manager Priya Nair gives you.\n\nThe kitchen has free coffee and tea. Clean the coffee machine on Fridays.\n",
 "travel": "# Travel\n\nBook a train for a trip of less than 400 km. For a longer trip you can book a flight in economy class.\n\nA hotel night can cost up to 135 EUR. In London and Zurich the limit is 190 EUR.\n\nBook all travel with the agency Northwind Travel at least 10 days before the trip.\n\nA taxi is paid only between 22:00 and 06:00, or when you carry equipment.\n",
 "holidays": "# Holidays and leave\n\nEach employee has 27 days of paid holiday in a year. You can carry 5 days into the next year, and they end on 31 March.\n\nAsk for a holiday of more than 3 days at least 4 weeks before it starts. Your team lead approves it.\n\nWhen you are ill, tell your team lead before 09:30. From the third day of illness you need a note of a doctor.\n\nA new parent gets 16 weeks of paid leave.\n",
 "expenses": "# Expenses\n\nSend each expense in the tool Ledgerly before the 5th day of the next month. Add a photo of the receipt.\n\nA meal on a business trip can cost up to 38 EUR a day. Alcohol is not paid.\n\nAn expense of more than 500 EUR needs the approval of the finance lead, Tomas Berg, before you pay.\n\nThe company pays the money back with the salary of the next month.\n",
 "equipment": "# Equipment\n\nEach employee gets a laptop, which is replaced after 4 years. You can select a 14 inch or a 16 inch model.\n\nThe budget for a home office is 450 EUR, one time. It covers a chair, a desk or a screen.\n\nA lost or stolen laptop must be reported to the IT desk in 2 hours, at it-desk@harbor.example.\n\nDo not install software that is not on the approved list.\n",
 "security": "# Security\n\nUse the password manager Vaultkey for all passwords. A password has at least 14 characters.\n\nThe second factor is a hardware key. Each employee gets two keys.\n\nLock your screen when you leave your desk. A screen locks by itself after 5 minutes.\n\nReport a suspicious email to phish@harbor.example. Do not open its links.\n",
 "meetings": "# Meetings\n\nThe all-hands meeting is each Monday at 10:15 in the room Lighthouse.\n\nA meeting has an agenda, or it does not take place. The default length is 25 minutes.\n\nWednesday afternoon has no meetings, so that everybody can do focused work.\n\nNotes of a meeting go in the shared folder in 24 hours.\n",
 "onboarding": "# First week\n\nOn your first day, come at 09:00. Your buddy shows you the office and has lunch with you.\n\nYou get your laptop and your hardware keys on the first day, from the IT desk on the second floor.\n\nIn the first week you read this handbook and do the security training, which needs about 90 minutes.\n\nThe trial period is 3 months.\n",
}
for name, text in small.items():
    open(os.path.join(out, name + ".md"), "w").write(text)
if size == "large":
    # Three long files (about 2,500 words each): many clauses, a few with a fact.
    topics = {
     "procurement": ("Procurement rules", {40: "A purchase of more than 2,000 EUR needs three offers from different suppliers.", 70: "The preferred supplier for office furniture is Fjordline Interiors."}),
     "data-retention": ("Data retention rules", {30: "Invoices are kept for 8 years and then deleted.", 65: "Recordings of customer calls are deleted after 45 days."}),
     "facilities": ("Building and facilities", {55: "The bicycle room is in the basement, and its door code is 4418.", 75: "The fire assembly point is the car park behind the bakery on Mill Lane."}),
    }
    subjects = ["requests", "records", "reviews", "reports", "changes", "exceptions", "contracts", "audits", "handovers", "renewals"]
    for name, (title, facts) in topics.items():
        lines = ["# " + title, ""]
        for i in range(1, 81):
            if i in facts:
                lines.append(f"{i}. {facts[i]}")
            else:
                s = subjects[i % len(subjects)]
                lines.append(f"{i}. For {s} of type {i}, the responsible team writes down the reason, the date and the person who decided, and keeps this with the other {s} of the same quarter.")
            lines.append("")
        open(os.path.join(out, name + ".md"), "w").write("\n".join(lines))
