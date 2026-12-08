-- Every board seats the countries its lattice misses, which renumbers every tile: the rooms kept on the old boards do
-- not restore, so they go.
DELETE FROM rooms;
