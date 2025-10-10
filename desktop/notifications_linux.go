//go:build linux

package main

import (
	"os/exec"
)

type notifier struct{}

func (n *notifier) NotifyDown(domain, message string) error {
	title, body := formatDownMessage(domain, message)
	return n.sendNotification(title, body)
}

func (n *notifier) NotifyUp(domain string) error {
	title, body := formatUpMessage(domain)
	return n.sendNotification(title, body)
}

func (n *notifier) NotifySSLExpiring(domain string, days int) error {
	title, body := formatSSLExpiringMessage(domain, days)
	return n.sendNotification(title, body)
}

func (n *notifier) sendNotification(title, message string) error {
	cmd := exec.Command("notify-send", "-u", "critical", "-t", "0", title, message)
	return cmd.Run()
}
