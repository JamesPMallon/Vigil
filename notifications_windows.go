//go:build windows
package main

type notifier struct{}

func (n *notifier) NotifyDown(domain, message string) error {
	title, body := formatDownMessage(domain, message)
	return n.sendNotificationWithIcon(title, body, "Error")
}

func (n *notifier) NotifyUp(domain string) error {
	title, body := formatUpMessage(domain)
	return n.sendNotificationWithIcon(title, body, "Asterisk")
}

func (n *notifier) NotifySSLExpiring(domain string, days int) error {
	title, body := formatSSLExpiringMessage(domain, days)
	icon := "Warning"
	if days <= 1 {
		icon = "Error"
	}
	return n.sendNotificationWithIcon(title, body, icon)
}

func (n *notifier) sendNotificationWithIcon(title, message, iconType string) error {
	go showNotificationDirect(title, message, iconType)
	return nil
}
