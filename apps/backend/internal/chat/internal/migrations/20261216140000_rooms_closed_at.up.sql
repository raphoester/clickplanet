ALTER TABLE rooms ADD COLUMN closed_at timestamptz;

UPDATE rooms SET closed_at = now() WHERE closed;

ALTER TABLE rooms ADD CONSTRAINT rooms_closed_at CHECK (closed = (closed_at IS NOT NULL));
