package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Monitor struct {
	db            *Database
	notifier      Notifier
	stopChan      chan struct{}
	wg            sync.WaitGroup
	notifiedSSL30 map[int64]bool
	notifiedSSL7  map[int64]bool
	notifiedSSL1  map[int64]bool
	notifiedDown  map[int64]bool
	mu            sync.Mutex
}

func NewMonitor(db *Database, notifier Notifier) *Monitor {
	return &Monitor{
		db:            db,
		notifier:      notifier,
		stopChan:      make(chan struct{}),
		notifiedSSL30: make(map[int64]bool),
		notifiedSSL7:  make(map[int64]bool),
		notifiedSSL1:  make(map[int64]bool),
		notifiedDown:  make(map[int64]bool),
	}
}

func (m *Monitor) Start() {
	m.wg.Add(1)
	go m.monitorLoop()
}

func (m *Monitor) Stop() {
	close(m.stopChan)
	m.wg.Wait()
}

func (m *Monitor) monitorLoop() {
	defer m.wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	m.checkAllDomains()

	for {
		select {
		case <-ticker.C:
			m.checkAllDomains()
		case <-m.stopChan:
			return
		}
	}
}

func (m *Monitor) checkAllDomains() {
	domains, err := m.db.GetDomains()
	if err != nil {
		return
	}

	for _, domain := range domains {
		if time.Since(domain.LastChecked) >= time.Duration(domain.CheckInterval)*time.Second {
			go m.checkDomain(domain)
		}
	}
}

func (m *Monitor) checkDomain(domain Domain) {
	status := m.performCheck(domain.Domain)
	status.DomainID = domain.ID
	status.CheckedAt = time.Now()

	m.db.SaveStatus(status)
	m.db.UpdateLastChecked(domain.ID)

	m.handleNotifications(domain, status)
}

func (m *Monitor) performCheck(domain string) DomainStatus {
	status := DomainStatus{}

	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil
		},
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: false,
			},
		},
	}

	url := domain
	if len(domain) > 0 && domain[0] != 'h' {
		url = "https://" + domain
	}

	resp, err := client.Get(url)
	if err != nil {
		status.IsUp = false
		status.ErrorMessage = err.Error()
		return status
	}
	defer resp.Body.Close()

	status.HTTPStatus = resp.StatusCode
	status.IsUp = true

	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		status.SSLExpiry = cert.NotAfter
		daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)
		status.SSLDaysLeft = daysLeft
	}

	return status
}

func (m *Monitor) handleNotifications(domain Domain, status DomainStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !status.IsUp {
		if !m.notifiedDown[domain.ID] {
			if err := m.notifier.NotifyDown(domain.Domain, status.ErrorMessage); err != nil {
				fmt.Printf("Failed to send down notification for %s: %v\n", domain.Domain, err)
			} else {
				fmt.Printf("Sent down notification for %s\n", domain.Domain)
			}
			m.notifiedDown[domain.ID] = true
		}
		m.notifiedSSL30[domain.ID] = false
		m.notifiedSSL7[domain.ID] = false
		m.notifiedSSL1[domain.ID] = false
		return
	}

	if m.notifiedDown[domain.ID] {
		if err := m.notifier.NotifyUp(domain.Domain); err != nil {
			fmt.Printf("Failed to send recovery notification for %s: %v\n", domain.Domain, err)
		} else {
			fmt.Printf("Sent recovery notification for %s\n", domain.Domain)
		}
	}

	m.notifiedDown[domain.ID] = false

	if status.SSLDaysLeft <= 1 && !m.notifiedSSL1[domain.ID] {
		if err := m.notifier.NotifySSLExpiring(domain.Domain, 1); err != nil {
			fmt.Printf("Failed to send SSL expiring notification for %s: %v\n", domain.Domain, err)
		} else {
			fmt.Printf("Sent SSL expiring (1 day) notification for %s\n", domain.Domain)
		}
		m.notifiedSSL1[domain.ID] = true
		return
	}

	if status.SSLDaysLeft <= 7 && !m.notifiedSSL7[domain.ID] {
		if err := m.notifier.NotifySSLExpiring(domain.Domain, 7); err != nil {
			fmt.Printf("Failed to send SSL expiring notification for %s: %v\n", domain.Domain, err)
		} else {
			fmt.Printf("Sent SSL expiring (7 days) notification for %s\n", domain.Domain)
		}
		m.notifiedSSL7[domain.ID] = true
		return
	}

	if status.SSLDaysLeft <= 30 && !m.notifiedSSL30[domain.ID] {
		if err := m.notifier.NotifySSLExpiring(domain.Domain, 30); err != nil {
			fmt.Printf("Failed to send SSL expiring notification for %s: %v\n", domain.Domain, err)
		} else {
			fmt.Printf("Sent SSL expiring (30 days) notification for %s\n", domain.Domain)
		}
		m.notifiedSSL30[domain.ID] = true
		return
	}

	if status.SSLDaysLeft > 30 {
		m.notifiedSSL30[domain.ID] = false
		m.notifiedSSL7[domain.ID] = false
		m.notifiedSSL1[domain.ID] = false
	}
}

func (m *Monitor) CheckNow(domainID int64) error {
	domains, err := m.db.GetDomains()
	if err != nil {
		return err
	}

	for _, domain := range domains {
		if domain.ID == domainID {
			m.checkDomain(domain)
			return nil
		}
	}

	return fmt.Errorf("domain not found")
}
