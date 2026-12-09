ALTER TABLE bots DROP COLUMN clicks;
UPDATE rooms SET clicks_per_second = 4, click_burst = 8;
UPDATE players SET clicks = least(clicks, 8);
ALTER TABLE rooms DROP COLUMN enemy_click_cost;
UPDATE rules SET clicks_per_second = 4, click_burst = 8 WHERE name = 'default';
ALTER TABLE rules DROP COLUMN enemy_click_cost;
