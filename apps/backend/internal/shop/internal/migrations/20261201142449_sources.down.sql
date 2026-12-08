DROP INDEX payments_source;
DROP INDEX checkouts_source;
ALTER TABLE payments DROP COLUMN source;
ALTER TABLE checkouts DROP COLUMN source;
