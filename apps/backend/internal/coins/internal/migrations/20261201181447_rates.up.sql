CREATE TABLE rates (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    rates     jsonb   NOT NULL CHECK (jsonb_typeof(rates) = 'object')
);

INSERT INTO rates (rates) VALUES ('{"missions": {
    "takeFor": {"coins": 1, "per": 10},
    "takeFrom": {"coins": 1, "per": 5},
    "takeIn": {"coins": 0, "per": 1},
    "takeFromIn": {"coins": 3, "per": 5},
    "catchBoxes": {"coins": 10, "per": 1},
    "answerQuizzes": {"coins": 15, "per": 1},
    "bombIn": {"coins": 25, "per": 1},
    "shieldTiles": {"coins": 20, "per": 1},
    "fortifyTiles": {"coins": 1, "per": 1}
}}');
