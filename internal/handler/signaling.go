package handler

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/go-chi/chi/v5"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// Client represents a connected WebSocket client
type Client struct {
	ID   string
	Conn *websocket.Conn
	Send chan []byte
}

// SignalingHub manages WebSocket connections and message routing
type SignalingHub struct {
	clients   map[string]*Client
	broadcast chan []byte
	register  chan *Client
	unregister chan *Client
	mu        sync.RWMutex
}

// NewSignalingHub creates a new signaling hub
func NewSignalingHub() *SignalingHub {
	return &SignalingHub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's event loop
func (h *SignalingHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.RLock()
			for _, client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client.ID)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// SignalingMessage represents a WebRTC signaling message
type SignalingMessage struct {
	Type   string      `json:"type"`   // "offer", "answer", "ice-candidate", "chat"
	From   string      `json:"from"`   // Sender client ID
	To     string      `json:"to"`     // Target client ID (empty for broadcast)
	Data interface{}  `json:"data"`   // SDP or ICE candidate data
}

// HandleSignaling handles WebSocket upgrade and client communication
func (h *SignalingHub) HandleSignaling(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusBadRequest)
		return
	}

	clientID := r.URL.Query().Get("id")
	if clientID == "" {
		clientID = conn.RemoteAddr().String()
	}

	client := &Client{
		ID:   clientID,
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	h.register <- client

	// Start client goroutines
	go h.writePump(client)
	go h.readPump(client)
}

// writePump pumps messages from the hub to the WebSocket connection
func (h *SignalingHub) writePump(client *Client) {
	defer func() {
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

// readPump pumps messages from the WebSocket connection to the hub
func (h *SignalingHub) readPump(client *Client) {
	defer func() {
		h.unregister <- client
		client.Conn.Close()
	}()

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				break
			}
			break
		}

		var signalingMsg SignalingMessage
		if err := json.Unmarshal(message, &signalingMsg); err != nil {
			continue
		}

		signalingMsg.From = client.ID

		// If "to" is specified, send to that specific client
		if signalingMsg.To != "" {
			h.mu.RLock()
			targetClient, exists := h.clients[signalingMsg.To]
			h.mu.RUnlock()
			
			if exists {
				msgBytes, _ := json.Marshal(signalingMsg)
				select {
				case targetClient.Send <- msgBytes:
				default:
					// Target client buffer is full, skip
				}
			}
		} else {
			// Broadcast to all clients
			msgBytes, _ := json.Marshal(signalingMsg)
			h.broadcast <- msgBytes
		}
	}
}

// HandleSignalingHTTP serves the WebRTC signaling page
func (h *Handler) HandleSignaling(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web-client/index.html")
}

// Add signaling routes to the router
func (h *Handler) AddSignalingRoutes(r chi.Router, hub *SignalingHub) {
	r.Get("/ws", hub.HandleSignaling)
	r.Get("/", h.HandleSignaling)
}
