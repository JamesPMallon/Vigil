CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS domains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    domain TEXT NOT NULL,
    check_interval INTEGER NOT NULL DEFAULT 300,
    last_checked DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user_id, domain)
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
CREATE INDEX IF NOT EXISTS idx_domains_user_id ON domains(user_id);
