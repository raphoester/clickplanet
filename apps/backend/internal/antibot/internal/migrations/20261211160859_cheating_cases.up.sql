CREATE TYPE cheating_case_capture AS ENUM ('report', 'backfill');

CREATE TABLE cheating_cases (
    report_id   uuid PRIMARY KEY,
    reporter    uuid,
    text        text                  NOT NULL,
    reported_at timestamptz           NOT NULL,
    frozen_at   timestamptz           NOT NULL,
    capture     cheating_case_capture NOT NULL,
    since       timestamptz           NOT NULL,
    until       timestamptz           NOT NULL
);

CREATE INDEX cheating_cases_reporter ON cheating_cases (reporter) WHERE reporter IS NOT NULL;

CREATE TABLE cheating_case_accounts (
    report_id uuid    NOT NULL REFERENCES cheating_cases,
    label     text    NOT NULL,
    account   uuid,
    reported  boolean NOT NULL,
    made_at   timestamptz,
    takes     bytea   NOT NULL,
    PRIMARY KEY (report_id, label)
);

CREATE INDEX cheating_case_accounts_account ON cheating_case_accounts (account) WHERE account IS NOT NULL;
