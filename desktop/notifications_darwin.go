//go:build darwin

package main

import (
	"fmt"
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
	script := fmt.Sprintf(`display notification "%s" with title "%s" sound name "default"`, message, title)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}
