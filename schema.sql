CREATE TABLE IF NOT EXISTS domains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    domain TEXT NOT NULL UNIQUE,
    check_interval INTEGER NOT NULL DEFAULT 300,
    last_checked DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS domain_status (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    domain_id INTEGER NOT NULL,
    http_status INTEGER NOT NULL DEFAULT 0,
    is_up BOOLEAN NOT NULL DEFAULT 0,
    ssl_expiry DATETIME,
    ssl_days_left INTEGER DEFAULT 0,
    error_message TEXT,
    checked_at DATETIME NOT NULL,
    FOREIGN KEY (domain_id) REFERENCES domains(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_domain_status_domain_id ON domain_status(domain_id);
CREATE INDEX IF NOT EXISTS idx_domain_status_checked_at ON domain_status(checked_at);
