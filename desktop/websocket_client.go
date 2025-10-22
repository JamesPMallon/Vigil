package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type WSClient struct {
	conn           *websocket.Conn
	baseURL        string
	token          string
	reconnectDelay time.Duration
	onMessage      func(msg WSMessage)
	mu             sync.Mutex
	connected      bool
	stopChan       chan struct{}
	notifier       Notifier
}

type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type StatusUpdate struct {
	Domain Domain       `json:"domain"`
	Status DomainStatus `json:"status"`
}

func NewWSClient(baseURL, token string, notifier Notifier) *WSClient {
	// Ensure baseURL has a scheme
	if len(baseURL) > 0 && baseURL[0] != 'h' {
		baseURL = "http://" + baseURL
	}

	return &WSClient{
		baseURL:        baseURL,
		token:          token,
		reconnectDelay: 5 * time.Second,
		stopChan:       make(chan struct{}),
		notifier:       notifier,
	}
}

func (ws *WSClient) Connect() error {
	u, err := url.Parse(ws.baseURL)
	if err != nil {
		return err
	}

	// Convert http/https to ws/wss
	scheme := "ws"
	if u.Scheme == "https" {
		scheme = "wss"
	}

	wsURL := fmt.Sprintf("%s://%s/api/ws", scheme, u.Host)

	header := make(map[string][]string)
	header["Authorization"] = []string{"Bearer " + ws.token}

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}

	ws.mu.Lock()
	ws.conn = conn
	ws.connected = true
	ws.mu.Unlock()

	go ws.readPump()
	go ws.keepAlive()

	log.Println("WebSocket connected")
	return nil
}

func (ws *WSClient) readPump() {
	defer func() {
		ws.mu.Lock()
		ws.connected = false
		if ws.conn != nil {
			ws.conn.Close()
		}
		ws.mu.Unlock()
		log.Println("WebSocket disconnected")
		ws.reconnect()
	}()

	for {
		var msg WSMessage
		err := ws.conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			return
		}

		ws.handleMessage(msg)
	}
}

func (ws *WSClient) handleMessage(msg WSMessage) {
	switch msg.Type {
	case "status_update":
		var update StatusUpdate
		if err := json.Unmarshal(msg.Payload, &update); err != nil {
			log.Printf("Error unmarshaling status update: %v", err)
			return
		}

		// Trigger desktop notification based on status
		ws.sendNotification(update)

		// Call custom message handler if set
		if ws.onMessage != nil {
			ws.onMessage(msg)
		}

	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

func (ws *WSClient) sendNotification(update StatusUpdate) {
	if ws.notifier == nil {
		return
	}

	status := update.Status
	domain := update.Domain.Domain

	if !status.IsUp {
		ws.notifier.NotifyDown(domain, status.ErrorMessage)
	} else if status.SSLDaysLeft <= 1 {
		ws.notifier.NotifySSLExpiring(domain, 1)
	} else if status.SSLDaysLeft <= 7 {
		ws.notifier.NotifySSLExpiring(domain, 7)
	} else if status.SSLDaysLeft <= 30 {
		ws.notifier.NotifySSLExpiring(domain, 30)
	}
}

func (ws *WSClient) keepAlive() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ws.mu.Lock()
			if ws.conn != nil && ws.connected {
				if err := ws.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					log.Printf("Error sending ping: %v", err)
				}
			}
			ws.mu.Unlock()
		case <-ws.stopChan:
			return
		}
	}
}

func (ws *WSClient) reconnect() {
	select {
	case <-ws.stopChan:
		return
	default:
	}

	log.Printf("Reconnecting in %v...", ws.reconnectDelay)
	time.Sleep(ws.reconnectDelay)

	if err := ws.Connect(); err != nil {
		log.Printf("Reconnect failed: %v", err)
		ws.reconnect()
	}
}

func (ws *WSClient) SetMessageHandler(handler func(msg WSMessage)) {
	ws.onMessage = handler
}

func (ws *WSClient) Close() {
	close(ws.stopChan)
	ws.mu.Lock()
	if ws.conn != nil {
		ws.conn.Close()
	}
	ws.mu.Unlock()
}

func (ws *WSClient) IsConnected() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return ws.connected
}
