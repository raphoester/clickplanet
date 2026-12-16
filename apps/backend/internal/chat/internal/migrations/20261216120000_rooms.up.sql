CREATE TYPE room_kind AS ENUM ('clash');

CREATE TABLE rooms (
    room   text      PRIMARY KEY,
    kind   room_kind NOT NULL,
    closed boolean   NOT NULL
);

CREATE TABLE room_writers (
    room       text    NOT NULL REFERENCES rooms (room),
    account_id uuid    NOT NULL,
    version    bigint  NOT NULL CHECK (version >= 0),
    writes     boolean NOT NULL,
    final      boolean NOT NULL,
    PRIMARY KEY (room, account_id)
);
