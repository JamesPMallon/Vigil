package main

import (
	"context"
)

type App struct {
	ctx     context.Context
	db      *Database
	monitor *Monitor
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	db, err := NewDatabase()
	if err != nil {
		panic(err)
	}
	a.db = db

	notifier := NewNotifier()
	a.monitor = NewMonitor(db, notifier)
	a.monitor.Start()
}

func (a *App) shutdown(ctx context.Context) {
	if a.monitor != nil {
		a.monitor.Stop()
	}
	if a.db != nil {
		a.db.Close()
	}
}

type DomainWithStatus struct {
	Domain
	Status *DomainStatus `json:"status"`
}

func (a *App) GetDomains() ([]DomainWithStatus, error) {
	domains, err := a.db.GetDomains()
	if err != nil {
		return nil, err
	}

	result := make([]DomainWithStatus, len(domains))
	for i, domain := range domains {
		status, err := a.db.GetLatestStatus(domain.ID)
		if err != nil {
			return nil, err
		}
		result[i] = DomainWithStatus{
			Domain: domain,
			Status: status,
		}
	}

	return result, nil
}

func (a *App) AddDomain(domain string, checkInterval int) (*Domain, error) {
	d, err := a.db.AddDomain(domain, checkInterval)
	if err != nil {
		return nil, err
	}

	// Trigger immediate check for the new domain
	go a.monitor.CheckNow(d.ID)

	return d, nil
}

func (a *App) UpdateDomain(id int64, domain string, checkInterval int) error {
	err := a.db.UpdateDomain(id, domain, checkInterval)
	if err != nil {
		return err
	}

	// Trigger immediate check for the updated domain
	go a.monitor.CheckNow(id)

	return nil
}

func (a *App) DeleteDomain(id int64) error {
	return a.db.DeleteDomain(id)
}

func (a *App) CheckDomainNow(id int64) error {
	return a.monitor.CheckNow(id)
}

func (a *App) GetDomainHistory(domainID int64) ([]DomainStatus, error) {
	return a.db.GetDomainStatuses(domainID, 50)
}
