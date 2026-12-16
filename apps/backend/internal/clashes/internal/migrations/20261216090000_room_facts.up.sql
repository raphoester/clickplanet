ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashPlayerJoined';
ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashPlayerLeft';
ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashPlayerKicked';
ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashBetChanged';
ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashBetsLocked';
ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'clashes.v1.ClashRulesChanged';
