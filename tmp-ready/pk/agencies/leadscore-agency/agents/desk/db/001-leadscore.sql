CREATE TABLE leads (
  id INTEGER PRIMARY KEY,
  created_at TEXT NOT NULL,
  ref TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL DEFAULT '',
  company TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  -- The groups of the fairness check. 'unknown' when the lead has none.
  segment TEXT NOT NULL DEFAULT 'unknown',
  source TEXT NOT NULL DEFAULT 'unknown',
  industry TEXT NOT NULL DEFAULT 'unknown',
  -- What the rules read. NULL is "not known", which is not the same as 0 or no.
  role TEXT,
  urgency TEXT,
  employees REAL,
  visits REAL,
  pricing_views REAL,
  timeline_days REAL,
  replied INTEGER,
  demo_requested INTEGER,
  budget_confirmed INTEGER,
  has_contact INTEGER NOT NULL DEFAULT 0,
  -- The fields that the reader agent took from the note.
  from_note TEXT NOT NULL DEFAULT '',
  score INTEGER,
  grade TEXT,
  outcome TEXT,
  outcome_at TEXT
);

-- One rule: when <field> <op> <value> is true for a lead, the lead gets the
-- points. Rules with the same factor answer one question about the lead: only
-- the one with the most points (plus or minus) counts.
--   kind  profile: who the lead is     behaviour: what the lead did or said
--   op    eq, gte, lte, yes, no, unknown
CREATE TABLE rules (
  id INTEGER PRIMARY KEY,
  factor TEXT NOT NULL,
  kind TEXT NOT NULL,
  field TEXT NOT NULL,
  op TEXT NOT NULL,
  value TEXT NOT NULL DEFAULT '',
  points REAL NOT NULL,
  label TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1
);

-- The rules that counted for each lead, written when the lead is scored.
CREATE TABLE lead_factors (
  lead_id INTEGER NOT NULL,
  rule_id INTEGER NOT NULL,
  factor TEXT NOT NULL,
  kind TEXT NOT NULL,
  label TEXT NOT NULL,
  points REAL NOT NULL
);
CREATE INDEX lead_factors_lead ON lead_factors (lead_id);

-- One row for each field of each lead that a rule can read.
CREATE VIEW lead_values AS
            SELECT id AS lead_id, 'segment' AS field, NULLIF(segment, 'unknown') AS val FROM leads
  UNION ALL SELECT id, 'source', NULLIF(source, 'unknown') FROM leads
  UNION ALL SELECT id, 'industry', NULLIF(industry, 'unknown') FROM leads
  UNION ALL SELECT id, 'role', role FROM leads
  UNION ALL SELECT id, 'urgency', urgency FROM leads
  UNION ALL SELECT id, 'employees', employees FROM leads
  UNION ALL SELECT id, 'visits', visits FROM leads
  UNION ALL SELECT id, 'pricing_views', pricing_views FROM leads
  UNION ALL SELECT id, 'timeline_days', timeline_days FROM leads
  UNION ALL SELECT id, 'replied', replied FROM leads
  UNION ALL SELECT id, 'demo_requested', demo_requested FROM leads
  UNION ALL SELECT id, 'budget_confirmed', budget_confirmed FROM leads
  UNION ALL SELECT id, 'has_contact', has_contact FROM leads;

-- The rules that are true for each lead. rn = 1 is the one that counts.
CREATE VIEW rule_matches AS
  SELECT v.lead_id, r.id AS rule_id, r.factor, r.kind, r.label, r.points,
         row_number() OVER (PARTITION BY v.lead_id, r.factor ORDER BY abs(r.points) DESC, r.id) AS rn
  FROM rules r
  JOIN lead_values v ON v.field = r.field
  WHERE r.enabled = 1
    AND (   (r.op = 'eq'  AND v.val IS NOT NULL AND lower(CAST(v.val AS TEXT)) = lower(r.value))
         OR (r.op = 'gte' AND v.val IS NOT NULL AND CAST(v.val AS REAL) >= CAST(r.value AS REAL))
         OR (r.op = 'lte' AND v.val IS NOT NULL AND CAST(v.val AS REAL) <= CAST(r.value AS REAL))
         OR (r.op = 'yes' AND v.val IS NOT NULL AND CAST(v.val AS REAL) = 1)
         OR (r.op = 'no'  AND v.val IS NOT NULL AND CAST(v.val AS REAL) = 0)
         OR (r.op = 'unknown' AND v.val IS NULL));
