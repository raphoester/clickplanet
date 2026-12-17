ALTER TABLE clashes ADD COLUMN fixed_buy_in boolean NOT NULL DEFAULT false;
ALTER TABLE clashes ALTER COLUMN fixed_buy_in DROP DEFAULT;
