CREATE TYPE language_tag AS ENUM (
    'en', 'fr', 'de', 'tr', 'pt-BR', 'pl', 'id', 'es', 'cs',
    'ru', 'bg', 'sv', 'hu', 'ar', 'hi', 'vi', 'ms', 'zh-Hans', 'ja'
);

CREATE TABLE languages (
    account_id uuid         PRIMARY KEY,
    language   language_tag NOT NULL,
    picked     boolean      NOT NULL,
    told_at    timestamptz  NOT NULL
);
