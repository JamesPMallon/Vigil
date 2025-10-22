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
	hub           *Hub
	stopChan      chan struct{}
	wg            sync.WaitGroup
	notifiedSSL30 map[int64]bool
	notifiedSSL7  map[int64]bool
	notifiedSSL1  map[int64]bool
	notifiedDown  map[int64]bool
	mu            sync.Mutex
}

func NewMonitor(db *Database, hub *Hub) *Monitor {
	return &Monitor{
		db:            db,
		hub:           hub,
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
		fmt.Printf("Error getting domains: %v\n", err)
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

	// Broadcast status update via WebSocket
	if m.hub != nil {
		m.hub.BroadcastStatusUpdate(domain, status)
	}

	// Log status changes
	m.logStatusChange(domain, status)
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

	// Only 2XX and 3XX are considered "up" - site is accessible
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		status.IsUp = true
	} else {
		status.IsUp = false
		status.ErrorMessage = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		status.SSLExpiry = cert.NotAfter
		daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)
		status.SSLDaysLeft = daysLeft
	}

	return status
}

func (m *Monitor) logStatusChange(domain Domain, status DomainStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var alertMessage string
	shouldNotify := false

	if !status.IsUp {
		if !m.notifiedDown[domain.ID] {
			alertMessage = fmt.Sprintf("[ALERT] Domain DOWN: %s - Error: %s", domain.Domain, status.ErrorMessage)
			fmt.Println(alertMessage)
			m.notifiedDown[domain.ID] = true
			shouldNotify = true
		}
		m.notifiedSSL30[domain.ID] = false
		m.notifiedSSL7[domain.ID] = false
		m.notifiedSSL1[domain.ID] = false
		if shouldNotify {
			m.notifyGroupSubscribers(domain, alertMessage)
		}
		return
	}

	if m.notifiedDown[domain.ID] {
		alertMessage = fmt.Sprintf("[RECOVERY] Domain UP: %s", domain.Domain)
		fmt.Println(alertMessage)
		shouldNotify = true
	}

	m.notifiedDown[domain.ID] = false

	if status.SSLDaysLeft <= 1 && !m.notifiedSSL1[domain.ID] {
		alertMessage = fmt.Sprintf("[CRITICAL] SSL expires in 1 day: %s", domain.Domain)
		fmt.Println(alertMessage)
		m.notifiedSSL1[domain.ID] = true
		shouldNotify = true
	} else if status.SSLDaysLeft <= 7 && !m.notifiedSSL7[domain.ID] {
		alertMessage = fmt.Sprintf("[WARNING] SSL expires in 7 days: %s", domain.Domain)
		fmt.Println(alertMessage)
		m.notifiedSSL7[domain.ID] = true
		shouldNotify = true
	} else if status.SSLDaysLeft <= 30 && !m.notifiedSSL30[domain.ID] {
		alertMessage = fmt.Sprintf("[NOTICE] SSL expires in 30 days: %s", domain.Domain)
		fmt.Println(alertMessage)
		m.notifiedSSL30[domain.ID] = true
		shouldNotify = true
	}

	if status.SSLDaysLeft > 30 {
		m.notifiedSSL30[domain.ID] = false
		m.notifiedSSL7[domain.ID] = false
		m.notifiedSSL1[domain.ID] = false
	}

	if shouldNotify && alertMessage != "" {
		m.notifyGroupSubscribers(domain, alertMessage)
	}
}

func (m *Monitor) notifyGroupSubscribers(domain Domain, message string) {
	// If domain doesn't belong to a group, no need to notify
	if domain.GroupID == nil {
		return
	}

	// Get the group
	group, err := m.db.GetGroupByID(*domain.GroupID)
	if err != nil {
		fmt.Printf("Error getting group: %v\n", err)
		return
	}

	// Only notify if group is public
	if group == nil || !group.IsPublic {
		return
	}

	// Get all subscribers
	subscribers, err := m.db.GetGroupSubscribers(*domain.GroupID)
	if err != nil {
		fmt.Printf("Error getting subscribers: %v\n", err)
		return
	}

	// Log notification for each subscriber
	displayName := domain.Domain
	if domain.DisplayName != nil {
		displayName = *domain.DisplayName
	}

	for _, userID := range subscribers {
		user, err := m.db.GetUserByID(userID)
		if err != nil {
			continue
		}
		fmt.Printf("[GROUP NOTIFICATION] User %s notified about %s in group '%s': %s\n",
			user.Email, displayName, group.Name, message)
	}
}

func (m *Monitor) CheckNow(domainID int64) error {
	domain, err := m.db.GetDomainByID(domainID)
	if err != nil {
		return err
	}
	if domain == nil {
		return fmt.Errorf("domain not found")
	}

	m.checkDomain(*domain)
	return nil
}
