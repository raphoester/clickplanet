-- ClickPlanet's click quota. clicks_per_second and click_burst were an anti-script cap on each guest (4 a second, 8 at
-- once). They are now what a click costs to make: a seat holds click_burst clicks at most, a nation refills
-- clicks_per_second, split evenly between its seats, and a click on a tile of another nation takes enemy_click_cost.
ALTER TABLE rules ADD COLUMN enemy_click_cost real NOT NULL DEFAULT 2 CHECK (enemy_click_cost > 0);
ALTER TABLE rules ALTER COLUMN enemy_click_cost DROP DEFAULT;
UPDATE rules SET clicks_per_second = 2, click_burst = 45 WHERE name = 'default';

-- A room kept before plays the new values from the boot, and its bots start with no click.
ALTER TABLE rooms ADD COLUMN enemy_click_cost real NOT NULL DEFAULT 2;
ALTER TABLE rooms ALTER COLUMN enemy_click_cost DROP DEFAULT;
UPDATE rooms SET clicks_per_second = 2, click_burst = 45;

ALTER TABLE bots ADD COLUMN clicks real NOT NULL DEFAULT 0;
ALTER TABLE bots ALTER COLUMN clicks DROP DEFAULT;
