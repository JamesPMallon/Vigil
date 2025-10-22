package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type DomainRequest struct {
	Domain        string  `json:"domain"`
	DisplayName   *string `json:"displayName,omitempty"`
	GroupID       *int64  `json:"groupId,omitempty"`
	CheckInterval int     `json:"checkInterval"`
}

type GroupRequest struct {
	Name     string `json:"name"`
	IsPublic bool   `json:"isPublic"`
}

func NewAPIClient(baseURL string) *APIClient {
	// Ensure baseURL has a scheme
	if len(baseURL) > 0 && baseURL[0] != 'h' {
		baseURL = "http://" + baseURL
	}

	return &APIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *APIClient) SetToken(token string) {
	c.token = token
}

func (c *APIClient) Login(email, password string) (*LoginResponse, error) {
	req := LoginRequest{
		Email:    email,
		Password: password,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/auth/login",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("login failed: %s", string(bodyBytes))
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return nil, err
	}

	c.token = loginResp.Token
	return &loginResp, nil
}

func (c *APIClient) Register(email, password string) (*LoginResponse, error) {
	req := LoginRequest{
		Email:    email,
		Password: password,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/auth/register",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("registration failed: %s", string(bodyBytes))
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return nil, err
	}

	c.token = loginResp.Token
	return &loginResp, nil
}

func (c *APIClient) doRequest(method, path string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	return c.httpClient.Do(req)
}

func (c *APIClient) GetDomains() ([]DomainWithStatus, error) {
	resp, err := c.doRequest("GET", "/api/domains", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get domains: %s", string(bodyBytes))
	}

	var domains []DomainWithStatus
	if err := json.NewDecoder(resp.Body).Decode(&domains); err != nil {
		return nil, err
	}

	return domains, nil
}

func (c *APIClient) AddDomain(domain string, displayName *string, groupID *int64, checkInterval int) (*Domain, error) {
	req := DomainRequest{
		Domain:        domain,
		DisplayName:   displayName,
		GroupID:       groupID,
		CheckInterval: checkInterval,
	}

	resp, err := c.doRequest("POST", "/api/domains", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to add domain: %s", string(bodyBytes))
	}

	var domainResp Domain
	if err := json.NewDecoder(resp.Body).Decode(&domainResp); err != nil {
		return nil, err
	}

	return &domainResp, nil
}

func (c *APIClient) UpdateDomain(id int64, domain string, displayName *string, groupID *int64, checkInterval int) error {
	req := DomainRequest{
		Domain:        domain,
		DisplayName:   displayName,
		GroupID:       groupID,
		CheckInterval: checkInterval,
	}

	resp, err := c.doRequest("PUT", fmt.Sprintf("/api/domains/%d", id), req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update domain: %s", string(bodyBytes))
	}

	return nil
}

func (c *APIClient) DeleteDomain(id int64) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/api/domains/%d", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete domain: %s", string(bodyBytes))
	}

	return nil
}

func (c *APIClient) CheckDomainNow(id int64) error {
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/domains/%d/check", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to check domain: %s", string(bodyBytes))
	}

	return nil
}

func (c *APIClient) GetDomainHistory(id int64) ([]DomainStatus, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/domains/%d/history", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get domain history: %s", string(bodyBytes))
	}

	var history []DomainStatus
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return nil, err
	}

	return history, nil
}

// Group methods
func (c *APIClient) GetGroups() ([]Group, error) {
	resp, err := c.doRequest("GET", "/api/groups", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get groups: %s", string(bodyBytes))
	}

	var groups []Group
	if err := json.NewDecoder(resp.Body).Decode(&groups); err != nil {
		return nil, err
	}

	return groups, nil
}

func (c *APIClient) GetPublicGroups() ([]Group, error) {
	resp, err := c.doRequest("GET", "/api/groups/public", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get public groups: %s", string(bodyBytes))
	}

	var groups []Group
	if err := json.NewDecoder(resp.Body).Decode(&groups); err != nil {
		return nil, err
	}

	return groups, nil
}

func (c *APIClient) CreateGroup(name string, isPublic bool) (*Group, error) {
	req := GroupRequest{
		Name:     name,
		IsPublic: isPublic,
	}

	resp, err := c.doRequest("POST", "/api/groups", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create group: %s", string(bodyBytes))
	}

	var group Group
	if err := json.NewDecoder(resp.Body).Decode(&group); err != nil {
		return nil, err
	}

	return &group, nil
}

func (c *APIClient) UpdateGroup(id int64, name string, isPublic bool) error {
	req := GroupRequest{
		Name:     name,
		IsPublic: isPublic,
	}

	resp, err := c.doRequest("PUT", fmt.Sprintf("/api/groups/%d", id), req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update group: %s", string(bodyBytes))
	}

	return nil
}

func (c *APIClient) DeleteGroup(id int64) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/api/groups/%d", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete group: %s", string(bodyBytes))
	}

	return nil
}

func (c *APIClient) GetGroupDomains(id int64) ([]DomainWithStatus, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/groups/%d/domains", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get group domains: %s", string(bodyBytes))
	}

	var domains []DomainWithStatus
	if err := json.NewDecoder(resp.Body).Decode(&domains); err != nil {
		return nil, err
	}

	return domains, nil
}

// Subscription methods
func (c *APIClient) GetSubscriptions() ([]GroupSubscription, error) {
	resp, err := c.doRequest("GET", "/api/subscriptions", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get subscriptions: %s", string(bodyBytes))
	}

	var subscriptions []GroupSubscription
	if err := json.NewDecoder(resp.Body).Decode(&subscriptions); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (c *APIClient) SubscribeToGroup(groupID int64) (*GroupSubscription, error) {
	resp, err := c.doRequest("POST", fmt.Sprintf("/api/groups/%d/subscribe", groupID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to subscribe: %s", string(bodyBytes))
	}

	var subscription GroupSubscription
	if err := json.NewDecoder(resp.Body).Decode(&subscription); err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (c *APIClient) UnsubscribeFromGroup(groupID int64) error {
	resp, err := c.doRequest("DELETE", fmt.Sprintf("/api/groups/%d/subscribe", groupID), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to unsubscribe: %s", string(bodyBytes))
	}

	return nil
}
