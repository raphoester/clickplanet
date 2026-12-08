-- The room's owner holds its countdown: Play sends no newcomer to it.
ALTER TABLE rooms ADD COLUMN stopped boolean NOT NULL DEFAULT false;
ALTER TABLE rooms ALTER COLUMN stopped DROP DEFAULT;
