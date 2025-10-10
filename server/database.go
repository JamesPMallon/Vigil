package main

import (
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type Database struct {
	db *sql.DB
}

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Domain struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"userId"`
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

func NewDatabase(dbPath string) (*Database, error) {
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

// User methods
func (d *Database) CreateUser(email, passwordHash string) (*User, error) {
	result, err := d.db.Exec(
		"INSERT INTO users (email, password_hash, created_at) VALUES (?, ?, ?)",
		email, passwordHash, time.Now(),
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &User{
		ID:           id,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}, nil
}

func (d *Database) GetUserByEmail(email string) (*User, error) {
	var user User
	err := d.db.QueryRow(
		"SELECT id, email, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Database) GetUserByID(id int64) (*User, error) {
	var user User
	err := d.db.QueryRow(
		"SELECT id, email, password_hash, created_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Domain methods
func (d *Database) AddDomain(userID int64, domain string, checkInterval int) (*Domain, error) {
	result, err := d.db.Exec(
		"INSERT INTO domains (user_id, domain, check_interval, last_checked) VALUES (?, ?, ?, ?)",
		userID, domain, checkInterval, time.Now(),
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
		UserID:        userID,
		Domain:        domain,
		CheckInterval: checkInterval,
		LastChecked:   time.Now(),
	}, nil
}

func (d *Database) GetDomains() ([]Domain, error) {
	rows, err := d.db.Query("SELECT id, user_id, domain, check_interval, last_checked FROM domains")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []Domain
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(&domain.ID, &domain.UserID, &domain.Domain, &domain.CheckInterval, &domain.LastChecked); err != nil {
			return nil, err
		}
		domains = append(domains, domain)
	}

	return domains, rows.Err()
}

func (d *Database) GetDomainsByUserID(userID int64) ([]Domain, error) {
	rows, err := d.db.Query(
		"SELECT id, user_id, domain, check_interval, last_checked FROM domains WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []Domain
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(&domain.ID, &domain.UserID, &domain.Domain, &domain.CheckInterval, &domain.LastChecked); err != nil {
			return nil, err
		}
		domains = append(domains, domain)
	}

	return domains, rows.Err()
}

func (d *Database) GetDomainByID(id int64) (*Domain, error) {
	var domain Domain
	err := d.db.QueryRow(
		"SELECT id, user_id, domain, check_interval, last_checked FROM domains WHERE id = ?",
		id,
	).Scan(&domain.ID, &domain.UserID, &domain.Domain, &domain.CheckInterval, &domain.LastChecked)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &domain, nil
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
