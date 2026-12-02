-- Source of truth for the sqlite flags table: sqlc generates from it and
-- Open applies it. STRICT enforces column types; CHECKs mirror the
-- domain invariants so a bad row can't be written by any client.
CREATE TABLE IF NOT EXISTS flags (
    name           TEXT    NOT NULL PRIMARY KEY CHECK (name <> ''),
    state          INTEGER NOT NULL CHECK (state IN (0, 1)),
    default_state  INTEGER NOT NULL CHECK (default_state IN (0, 1)),
    ttl_unix_ns    INTEGER NOT NULL,                       -- absolute deadline, unix nanoseconds
    default_ttl_ns INTEGER NOT NULL CHECK (default_ttl_ns >= 0) -- 0 = no ttl
) STRICT;
