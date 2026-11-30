CREATE TABLE season_totals (
    season bigint NOT NULL PRIMARY KEY REFERENCES seasons (number),
    totals jsonb  NOT NULL
);
