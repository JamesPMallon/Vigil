package main

import "time"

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

type DomainWithStatus struct {
	Domain
	Status *DomainStatus `json:"status"`
}
