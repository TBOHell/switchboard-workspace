CREATE TABLE concept_sets (
    id BLOB PRIMARY KEY CHECK(length(id)=16),
    project TEXT NOT NULL,
    asset BLOB NOT NULL CHECK(length(asset)=16),
    revision INTEGER NOT NULL CHECK(revision>0),
    digest BLOB NOT NULL CHECK(length(digest)=32),
    method TEXT NOT NULL,
    recorded_us INTEGER NOT NULL CHECK(recorded_us>0),
    UNIQUE(project,asset,revision)
) STRICT;
CREATE TABLE concept_mentions (
    set_id BLOB NOT NULL REFERENCES concept_sets(id),
    concept BLOB NOT NULL CHECK(length(concept)=16),
    label TEXT NOT NULL,
    aliases TEXT NOT NULL,
    line INTEGER NOT NULL CHECK(line>0),
    start_byte INTEGER NOT NULL CHECK(start_byte>=0),
    end_byte INTEGER NOT NULL CHECK(end_byte>start_byte),
    PRIMARY KEY(set_id,line,concept)
) STRICT;
CREATE TABLE concept_links (
    id BLOB PRIMARY KEY CHECK(length(id)=16),
    set_id BLOB NOT NULL,
    line INTEGER NOT NULL,
    first_id BLOB NOT NULL,
    second_id BLOB NOT NULL CHECK(second_id<>first_id),
    kind TEXT NOT NULL CHECK(kind='same-line'),
    UNIQUE(set_id,line,first_id,second_id),
    FOREIGN KEY(set_id,line,first_id) REFERENCES concept_mentions(set_id,line,concept),
    FOREIGN KEY(set_id,line,second_id) REFERENCES concept_mentions(set_id,line,concept)
) STRICT;
CREATE TABLE concept_reviews (
    id BLOB PRIMARY KEY CHECK(length(id)=16),
    link BLOB NOT NULL REFERENCES concept_links(id),
    ordinal INTEGER NOT NULL CHECK(ordinal>0),
    decision TEXT NOT NULL CHECK(decision IN ('accepted','rejected')),
    recorded_us INTEGER NOT NULL CHECK(recorded_us>0),
    UNIQUE(link,ordinal)
) STRICT;
