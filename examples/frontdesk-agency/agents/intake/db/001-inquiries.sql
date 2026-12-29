CREATE TABLE inquiries (
  id INTEGER PRIMARY KEY,
  received_at TEXT NOT NULL,
  channel TEXT NOT NULL,
  message TEXT NOT NULL,
  urgency TEXT NOT NULL,
  category TEXT NOT NULL,
  summary TEXT NOT NULL,
  name TEXT NOT NULL,
  phone TEXT NOT NULL,
  email TEXT NOT NULL,
  address TEXT NOT NULL,
  reply TEXT NOT NULL,
  escalated INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'open'
);
