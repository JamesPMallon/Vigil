package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type Database struct {
	db *sql.DB
}

type Domain struct {
	ID            int64     `json:"id"`
	Domain        string    `json:"domain"`
	CheckInterval int       `json:"checkInterval"`
	LastChecked   time.Time `json:"lastChecked"`
}

type DomainStatus struct {
	ID             int64     `json:"id"`
	DomainID       int64     `json:"domainId"`
	HTTPStatus     int       `json:"httpStatus"`
	IsUp           bool      `json:"isUp"`
	SSLExpiry      time.Time `json:"sslExpiry"`
	SSLDaysLeft    int       `json:"sslDaysLeft"`
	ErrorMessage   string    `json:"errorMessage"`
	CheckedAt      time.Time `json:"checkedAt"`
}

func NewDatabase() (*Database, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get config directory: %w", err)
	}

	appDir := filepath.Join(configDir, "vigil")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create app directory: %w", err)
	}

	dbPath := filepath.Join(appDir, "domains.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	return &Database{db: db}, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}

func (d *Database) AddDomain(domain string, checkInterval int) (*Domain, error) {
	result, err := d.db.Exec(
		"INSERT INTO domains (domain, check_interval, last_checked) VALUES (?, ?, ?)",
		domain, checkInterval, time.Now(),
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Domain{
		ID:            id,
		Domain:        domain,
		CheckInterval: checkInterval,
		LastChecked:   time.Now(),
	}, nil
}

func (d *Database) GetDomains() ([]Domain, error) {
	rows, err := d.db.Query("SELECT id, domain, check_interval, last_checked FROM domains")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []Domain
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(&domain.ID, &domain.Domain, &domain.CheckInterval, &domain.LastChecked); err != nil {
			return nil, err
		}
		domains = append(domains, domain)
	}

	return domains, rows.Err()
}

func (d *Database) DeleteDomain(id int64) error {
	_, err := d.db.Exec("DELETE FROM domains WHERE id = ?", id)
	return err
}

func (d *Database) UpdateDomain(id int64, domain string, checkInterval int) error {
	_, err := d.db.Exec(
		"UPDATE domains SET domain = ?, check_interval = ? WHERE id = ?",
		domain, checkInterval, id,
	)
	return err
}

func (d *Database) UpdateLastChecked(domainID int64) error {
	_, err := d.db.Exec(
		"UPDATE domains SET last_checked = ? WHERE id = ?",
		time.Now(), domainID,
	)
	return err
}

func (d *Database) SaveStatus(status DomainStatus) error {
	_, err := d.db.Exec(
		`INSERT INTO domain_status (domain_id, http_status, is_up, ssl_expiry, ssl_days_left, error_message, checked_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		status.DomainID, status.HTTPStatus, status.IsUp, status.SSLExpiry, status.SSLDaysLeft, status.ErrorMessage, status.CheckedAt,
	)
	return err
}

func (d *Database) GetLatestStatus(domainID int64) (*DomainStatus, error) {
	var status DomainStatus
	err := d.db.QueryRow(
		`SELECT id, domain_id, http_status, is_up, ssl_expiry, ssl_days_left, error_message, checked_at
		 FROM domain_status
		 WHERE domain_id = ?
		 ORDER BY checked_at DESC
		 LIMIT 1`,
		domainID,
	).Scan(
		&status.ID, &status.DomainID, &status.HTTPStatus, &status.IsUp,
		&status.SSLExpiry, &status.SSLDaysLeft, &status.ErrorMessage, &status.CheckedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (d *Database) GetDomainStatuses(domainID int64, limit int) ([]DomainStatus, error) {
	rows, err := d.db.Query(
		`SELECT id, domain_id, http_status, is_up, ssl_expiry, ssl_days_left, error_message, checked_at
		 FROM domain_status
		 WHERE domain_id = ?
		 ORDER BY checked_at DESC
		 LIMIT ?`,
		domainID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statuses []DomainStatus
	for rows.Next() {
		var status DomainStatus
		if err := rows.Scan(
			&status.ID, &status.DomainID, &status.HTTPStatus, &status.IsUp,
			&status.SSLExpiry, &status.SSLDaysLeft, &status.ErrorMessage, &status.CheckedAt,
		); err != nil {
			return nil, err
		}
		statuses = append(statuses, status)
	}

	return statuses, rows.Err()
}
