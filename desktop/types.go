package main

import "time"

type Group struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Name      string    `json:"name"`
	IsPublic  bool      `json:"isPublic"`
	CreatedAt time.Time `json:"createdAt"`
}

type GroupSubscription struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"userId"`
	GroupID      int64     `json:"groupId"`
	SubscribedAt time.Time `json:"subscribedAt"`
}

type Domain struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"userId"`
	Domain        string    `json:"domain"`
	DisplayName   *string   `json:"displayName,omitempty"`
	GroupID       *int64    `json:"groupId,omitempty"`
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
