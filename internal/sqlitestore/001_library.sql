CREATE TABLE schema_migrations (
    migration_id INTEGER PRIMARY KEY CHECK (migration_id > 0),
    checksum BLOB NOT NULL CHECK (length(checksum) = 32),
    applied_at_us INTEGER NOT NULL
) STRICT;
CREATE TABLE asset_registrations (
    position INTEGER PRIMARY KEY CHECK (position > 0),
    event_id BLOB NOT NULL UNIQUE CHECK (
        length(event_id) = 16 AND substr(hex(event_id),13,1) = '7'
        AND substr(hex(event_id),17,1) IN ('8','9','A','B')),
    asset_id BLOB NOT NULL CHECK (
        length(asset_id) = 16 AND substr(hex(asset_id),13,1) = '7'
        AND substr(hex(asset_id),17,1) IN ('8','9','A','B')),
    project_id TEXT NOT NULL CHECK (length(project_id) > 0),
    previous_sequence INTEGER NOT NULL CHECK (previous_sequence >= 0),
    root_id TEXT NOT NULL CHECK (length(root_id) > 0),
    relative_path TEXT NOT NULL CHECK (length(relative_path) > 0),
    sha256 BLOB NOT NULL CHECK (length(sha256) = 32),
    byte_size INTEGER NOT NULL CHECK (byte_size >= 0),
    observed_at_us INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('register','copy','missing','confirm')),
    source_position INTEGER REFERENCES asset_registrations(position)
        CHECK (source_position < position),
    source_asset BLOB CHECK (length(source_asset) = 16),
    source_sequence INTEGER CHECK (source_sequence > 0),
    from_root TEXT,
    from_path TEXT,
    checksum BLOB NOT NULL CHECK (length(checksum) = 32),
    CHECK ((kind <> 'register') = (source_position IS NOT NULL)),
    CHECK ((kind = 'copy') = (source_asset IS NOT NULL)),
    CHECK ((kind = 'copy') = (source_sequence IS NOT NULL)),
    CHECK (kind <> 'copy' OR previous_sequence = 0),
    CHECK ((kind IN ('missing','confirm')) = (from_root IS NOT NULL)),
    CHECK ((kind IN ('missing','confirm')) = (from_path IS NOT NULL)),
    CHECK (kind <> 'missing' OR (byte_size = 0 AND sha256 = zeroblob(32)))
) STRICT;
CREATE INDEX asset_history ON asset_registrations(asset_id, position);
CREATE INDEX asset_sources ON asset_registrations(source_position);
