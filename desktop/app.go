package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// DefaultServerURL can be set at build time using ldflags
var DefaultServerURL = "http://localhost:8080"

type App struct {
	ctx       context.Context
	apiClient *APIClient
	wsClient  *WSClient
	notifier  Notifier
	config    *ClientConfig
}

type ClientConfig struct {
	ServerURL string `json:"serverUrl"`
	Token     string `json:"token"`
	Email     string `json:"email"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.notifier = NewNotifier()

	// Load saved configuration
	if err := a.loadConfig(); err != nil {
		fmt.Printf("No saved config: %v\n", err)
		a.config = &ClientConfig{}
	}

	// Set default server URL if not configured
	if a.config.ServerURL == "" {
		a.config.ServerURL = DefaultServerURL
		a.saveConfig()
	}

	// Initialize API client
	a.apiClient = NewAPIClient(a.config.ServerURL)
	if a.config.Token != "" {
		a.apiClient.SetToken(a.config.Token)

		// Connect WebSocket
		a.wsClient = NewWSClient(a.config.ServerURL, a.config.Token, a.notifier)
		if err := a.wsClient.Connect(); err != nil {
			fmt.Printf("Failed to connect WebSocket: %v\n", err)
		}
	}

	// Initialize system tray
	go a.setupSystray()
}

func (a *App) shutdown(ctx context.Context) {
	if a.wsClient != nil {
		a.wsClient.Close()
	}
	quitSystray()
}

func (a *App) beforeClose(ctx context.Context) bool {
	// Prevent window from closing and hide it instead
	runtime.WindowHide(ctx)
	// Return true to prevent the default close behavior
	return true
}

func (a *App) getConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(configDir, "vigil")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(appDir, "config.json"), nil
}

func (a *App) loadConfig() error {
	path, err := a.getConfigPath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	a.config = &ClientConfig{}
	return json.Unmarshal(data, a.config)
}

func (a *App) saveConfig() error {
	path, err := a.getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(a.config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Configuration methods
func (a *App) SetServerURL(serverURL string) error {
	a.config.ServerURL = serverURL
	a.apiClient = NewAPIClient(serverURL)

	// Reconnect WebSocket if we have a token
	if a.config.Token != "" {
		if a.wsClient != nil {
			a.wsClient.Close()
		}
		a.apiClient.SetToken(a.config.Token)
		a.wsClient = NewWSClient(serverURL, a.config.Token, a.notifier)
		if err := a.wsClient.Connect(); err != nil {
			return err
		}
	}

	return a.saveConfig()
}

func (a *App) GetConfig() *ClientConfig {
	return a.config
}

// Auth methods
func (a *App) Login(email, password string) error {
	if a.apiClient == nil {
		return fmt.Errorf("server URL not configured")
	}

	resp, err := a.apiClient.Login(email, password)
	if err != nil {
		return err
	}

	a.config.Token = resp.Token
	a.config.Email = email
	a.apiClient.SetToken(resp.Token)

	// Connect WebSocket
	if a.wsClient != nil {
		a.wsClient.Close()
	}
	a.wsClient = NewWSClient(a.config.ServerURL, a.config.Token, a.notifier)
	if err := a.wsClient.Connect(); err != nil {
		return err
	}

	return a.saveConfig()
}

func (a *App) Register(email, password string) error {
	if a.apiClient == nil {
		return fmt.Errorf("server URL not configured")
	}

	resp, err := a.apiClient.Register(email, password)
	if err != nil {
		return err
	}

	a.config.Token = resp.Token
	a.config.Email = email
	a.apiClient.SetToken(resp.Token)

	// Connect WebSocket
	if a.wsClient != nil {
		a.wsClient.Close()
	}
	a.wsClient = NewWSClient(a.config.ServerURL, a.config.Token, a.notifier)
	if err := a.wsClient.Connect(); err != nil {
		return err
	}

	return a.saveConfig()
}

func (a *App) Logout() error {
	a.config.Token = ""
	a.config.Email = ""

	if a.wsClient != nil {
		a.wsClient.Close()
		a.wsClient = nil
	}

	return a.saveConfig()
}

func (a *App) IsAuthenticated() bool {
	return a.config != nil && a.config.Token != ""
}

// Domain methods
func (a *App) GetDomains() ([]DomainWithStatus, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetDomains()
}

func (a *App) AddDomain(domain string, checkInterval int) (*Domain, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.AddDomain(domain, nil, nil, checkInterval)
}

func (a *App) UpdateDomain(id int64, domain string, checkInterval int) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.UpdateDomain(id, domain, nil, nil, checkInterval)
}

func (a *App) DeleteDomain(id int64) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.DeleteDomain(id)
}

func (a *App) CheckDomainNow(id int64) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.CheckDomainNow(id)
}

func (a *App) GetDomainHistory(domainID int64) ([]DomainStatus, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetDomainHistory(domainID)
}

// Group methods
func (a *App) GetGroups() ([]Group, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetGroups()
}

func (a *App) GetPublicGroups() ([]Group, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetPublicGroups()
}

func (a *App) CreateGroup(name string, isPublic bool) (*Group, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.CreateGroup(name, isPublic)
}

func (a *App) UpdateGroup(id int64, name string, isPublic bool) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.UpdateGroup(id, name, isPublic)
}

func (a *App) DeleteGroup(id int64) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.DeleteGroup(id)
}

func (a *App) GetGroupDomains(groupID int64) ([]DomainWithStatus, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetGroupDomains(groupID)
}

// Subscription methods
func (a *App) GetSubscriptions() ([]GroupSubscription, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.GetSubscriptions()
}

func (a *App) SubscribeToGroup(groupID int64) (*GroupSubscription, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.SubscribeToGroup(groupID)
}

func (a *App) UnsubscribeFromGroup(groupID int64) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.UnsubscribeFromGroup(groupID)
}

// Enhanced domain methods with group support
func (a *App) AddDomainWithGroup(domain string, displayName *string, groupID *int64, checkInterval int) (*Domain, error) {
	if a.apiClient == nil {
		return nil, fmt.Errorf("not connected to server")
	}
	return a.apiClient.AddDomain(domain, displayName, groupID, checkInterval)
}

func (a *App) UpdateDomainWithGroup(id int64, domain string, displayName *string, groupID *int64, checkInterval int) error {
	if a.apiClient == nil {
		return fmt.Errorf("not connected to server")
	}
	return a.apiClient.UpdateDomain(id, domain, displayName, groupID, checkInterval)
}

func (a *App) GetConnectionStatus() map[string]interface{} {
	status := map[string]interface{}{
		"configured":     a.config != nil && a.config.ServerURL != "",
		"authenticated":  a.IsAuthenticated(),
		"wsConnected":    false,
	}

	if a.wsClient != nil {
		status["wsConnected"] = a.wsClient.IsConnected()
	}

	return status
}

// Window management for system tray
func (a *App) HideWindow() {
	// runtime.WindowHide will be called from systray on Windows
}

func (a *App) ShowWindow() {
	// runtime.WindowShow will be called from systray on Windows
}

func (a *App) MinimizeWindow() {
	// runtime.WindowMinimise will be called if needed
}
