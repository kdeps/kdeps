-- One row for each segment that a competitor sells to. The counts for the
-- questions come from here: a small model counted the lists of "segments" as
-- they are, and found the segment "small business, enterprise".
CREATE VIEW IF NOT EXISTS segment_counts AS
SELECT s.value AS segment, COUNT(*) AS competitors, group_concat(c.name, ', ') AS names
FROM competitors c, json_each('["' || replace(replace(c.segments, '"', ''), ', ', '","') || '"]') s
WHERE s.value != ''
GROUP BY s.value
ORDER BY competitors DESC, segment;

-- Who has a free plan, from the pricing model and the words of the price. It is
-- a column of the table, because a small model looks for it there.
ALTER TABLE competitors ADD COLUMN free_plan TEXT GENERATED ALWAYS AS (
  CASE WHEN lower(price) LIKE '%no free plan%' THEN 'no'
       WHEN pricing_model IN ('free', 'freemium', 'open-source')
         OR lower(price) LIKE '%free plan%'
         OR (lower(price) LIKE 'free%' AND lower(price) NOT LIKE 'free trial%') THEN 'yes'
       WHEN pricing_model = 'unknown' THEN 'unknown'
       ELSE 'no' END) VIRTUAL;
