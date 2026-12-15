UPDATE rules SET rules = rules - 'games';

ALTER TABLE clashes DROP COLUMN game;

DROP TYPE clash_game;
