ALTER TYPE outbox_event ADD VALUE 'flags.v1.FlagApprovalWithdrawn';
ALTER TYPE outbox_event ADD VALUE 'flags.v1.FlagRemoved';
CREATE INDEX time_grants_by_flag ON time_grants (flag, id);
