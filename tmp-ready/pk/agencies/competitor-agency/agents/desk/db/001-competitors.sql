CREATE TABLE competitors (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  researched_at TEXT NOT NULL,
  url TEXT NOT NULL,
  pricing_model TEXT NOT NULL,
  price TEXT NOT NULL,
  segments TEXT NOT NULL,
  strengths TEXT NOT NULL,
  weaknesses TEXT NOT NULL,
  summary TEXT NOT NULL,
  evidence TEXT NOT NULL,
  evidence_chars INTEGER NOT NULL,
  sources TEXT NOT NULL
);
