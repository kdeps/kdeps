-- One row for each segment that a competitor sells to. The agent loop reads it:
-- a small model counted the lists of "segments" as they are, and found the
-- segment "small business, enterprise".
CREATE VIEW IF NOT EXISTS segment_counts AS
SELECT s.value AS segment, COUNT(*) AS competitors, group_concat(c.name, ', ') AS names
FROM competitors c, json_each('["' || replace(replace(c.segments, '"', ''), ', ', '","') || '"]') s
WHERE s.value != ''
GROUP BY s.value
ORDER BY competitors DESC, segment;
