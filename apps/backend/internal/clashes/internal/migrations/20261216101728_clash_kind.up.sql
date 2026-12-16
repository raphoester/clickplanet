CREATE TYPE clash_kind AS ENUM ('real', 'test');

ALTER TABLE clashes ADD COLUMN kind clash_kind NOT NULL DEFAULT 'real';
ALTER TABLE clashes ALTER COLUMN kind DROP DEFAULT;
