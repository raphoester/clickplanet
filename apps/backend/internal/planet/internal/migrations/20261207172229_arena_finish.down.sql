UPDATE rule_sets SET rules = rules #- '{arena,endsWhen}';
DROP TABLE outbox;
DROP TYPE outbox_event;
DROP TABLE finished_arenas;
