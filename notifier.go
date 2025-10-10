package main

import "fmt"

type Notifier interface {
	NotifyDown(domain, message string) error
	NotifyUp(domain string) error
	NotifySSLExpiring(domain string, days int) error
}

func NewNotifier() Notifier {
	return &notifier{}
}

func formatDownMessage(domain, message string) (string, string) {
	title := "Domain Down Alert"
	body := fmt.Sprintf("Domain %s is not responding.\n\nError: %s", domain, message)
	return title, body
}

func formatUpMessage(domain string) (string, string) {
	title := "Domain Recovered"
	body := fmt.Sprintf("Domain %s is back online.", domain)
	return title, body
}

func formatSSLExpiringMessage(domain string, days int) (string, string) {
	title := "SSL Certificate Expiring"
	var body string
	if days == 1 {
		body = fmt.Sprintf("SSL certificate for %s expires tomorrow!", domain)
	} else {
		body = fmt.Sprintf("SSL certificate for %s expires in %d days.", domain, days)
	}
	return title, body
}
