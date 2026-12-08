-- A room's guests in their order of arrival: the first still in the room owns it, and may kick the others. A kicked
-- guest stays, kicked, so it never comes back. A room is its first match's id; its rows go with its last match.
CREATE TABLE room_guests (
    room    uuid    NOT NULL,
    guest   uuid    NOT NULL,
    arrival integer NOT NULL,
    kicked  boolean NOT NULL,
    PRIMARY KEY (room, guest)
);
