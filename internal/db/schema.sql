CREATE TABLE IF NOT EXISTS raw_log_lines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_name TEXT,
    log_file TEXT,
    line_number INTEGER NOT NULL,
    raw_line TEXT NOT NULL,
    log_timestamp TEXT,
    ingested_at TEXT DEFAULT CURRENT_TIMESTAMP,
    raw_hash TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS parsed_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    raw_line_id INTEGER NOT NULL,
    event_time TEXT,
    event_family TEXT,
    event_type TEXT,
    actor TEXT,
    target TEXT,
    skill TEXT,
    ability_name TEXT,
    amount INTEGER,
    damage_type TEXT,
    source_kind TEXT,
    is_proc_candidate INTEGER DEFAULT 0,
    proc_effect_name TEXT,
    special TEXT,
    parser_version TEXT DEFAULT 'v0.1',
    parsed_at TEXT DEFAULT CURRENT_TIMESTAMP,
    fight_id INTEGER,
    FOREIGN KEY(raw_line_id) REFERENCES raw_log_lines(id)
);

CREATE TABLE IF NOT EXISTS actors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    classification TEXT DEFAULT 'unknown',
    classification_confidence REAL DEFAULT 0,
    classification_source TEXT DEFAULT '',
    seen_as_actor_count INTEGER DEFAULT 0,
    seen_as_target_count INTEGER DEFAULT 0,
    first_seen_at TEXT DEFAULT CURRENT_TIMESTAMP,
    last_seen_at TEXT DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS fights (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL,
    duration_seconds INTEGER NOT NULL,
    total_events INTEGER NOT NULL,
    total_damage_done INTEGER DEFAULT 0,
    total_damage_taken INTEGER DEFAULT 0,
    primary_target TEXT
);

CREATE TABLE IF NOT EXISTS named_loot_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    npc TEXT NOT NULL,
    item TEXT NOT NULL,
    event_time TEXT,
    source_hash TEXT NOT NULL UNIQUE,
    recorded_at TEXT DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_raw_line_number ON raw_log_lines(line_number);
CREATE INDEX IF NOT EXISTS idx_raw_log_lines_file_line ON raw_log_lines(log_file, line_number);
CREATE INDEX IF NOT EXISTS idx_raw_log_lines_file_id ON raw_log_lines(log_file, id);
CREATE INDEX IF NOT EXISTS idx_raw_log_timestamp ON raw_log_lines(log_timestamp);

CREATE INDEX IF NOT EXISTS idx_parsed_events_actor ON parsed_events(actor);
CREATE INDEX IF NOT EXISTS idx_parsed_events_raw_line_id ON parsed_events(raw_line_id);
CREATE INDEX IF NOT EXISTS idx_parsed_events_target ON parsed_events(target);
CREATE INDEX IF NOT EXISTS idx_parsed_events_family ON parsed_events(event_family);
CREATE INDEX IF NOT EXISTS idx_parsed_events_type ON parsed_events(event_type);
CREATE INDEX IF NOT EXISTS idx_parsed_events_time ON parsed_events(event_time);
CREATE INDEX IF NOT EXISTS idx_parsed_events_fight_id ON parsed_events(fight_id);

CREATE INDEX IF NOT EXISTS idx_actors_classification ON actors(classification);
CREATE INDEX IF NOT EXISTS idx_named_loot_history_npc ON named_loot_history(npc);
CREATE INDEX IF NOT EXISTS idx_named_loot_history_item ON named_loot_history(item);
