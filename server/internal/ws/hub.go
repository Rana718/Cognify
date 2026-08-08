package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/fasthttp/websocket"
)

const (
	writeTimeout   = 10 * time.Second
	pongTimeout    = 70 * time.Second
	pingInterval   = 25 * time.Second
	readLimitBytes = 64 * 1024 * 1024
	sendBuffer     = 256
	lockTTL        = 5 * time.Minute
)

type Hub struct {
	reg *registry
	log *slog.Logger

	mu      sync.RWMutex
	clients map[string]*Client

	onFileUpdate  func(fileID string, update []byte, userID string)
	onFileHydrate func(fileID string) ([]byte, error)
}

func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		reg:     newRegistry(),
		log:     log,
		clients: make(map[string]*Client),
	}
}

func (h *Hub) OnFileUpdate(fn func(fileID string, update []byte, userID string)) {
	h.onFileUpdate = fn
}

func (h *Hub) OnFileHydrate(fn func(fileID string) ([]byte, error)) {
	h.onFileHydrate = fn
}

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	h.clients[c.id] = c
	h.mu.Unlock()
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	delete(h.clients, c.id)
	h.mu.Unlock()
	h.reg.leaveAll(c)
}

func (h *Hub) Emit(room, event string, data any) {
	h.emit(room, "", event, data, nil)
}

func (h *Hub) EmitExcept(room, exceptSocketID, event string, data any) {
	h.emit(room, exceptSocketID, event, data, nil)
}

func (h *Hub) EmitBinary(room, exceptSocketID, event string, payload []byte) {
	h.emit(room, exceptSocketID, event, nil, payload)
}

func (h *Hub) emit(room, except, event string, data any, binary []byte) {
	for _, c := range h.reg.members(room) {
		if except != "" && c.id == except {
			continue
		}
		c.Send(event, data, binary)
	}
}

func (h *Hub) EmitToUser(userID, event string, data any) {
	h.Emit(RoomUser(userID), event, data)
}

func (h *Hub) EmitToWorkspace(workspaceID, event string, data any) {
	h.Emit(RoomWorkspace(workspaceID), event, data)
}

func (h *Hub) EmitTreeUpdate(workspaceID, eventType string, payload any, exceptSocketID string) {
	h.emit(RoomWorkspace(workspaceID), exceptSocketID, EventWorkspaceTreeUpdate, TreeUpdate{
		Type:    eventType,
		Payload: payload,
	}, nil)
}

func (h *Hub) broadcastWorkspaceLocks(workspaceID string) {
	h.EmitToWorkspace(workspaceID, EventWorkspaceLocksUpdate, h.reg.workspaceLocks(workspaceID))
}

func (h *Hub) Shutdown() {
	h.mu.Lock()
	clients := make([]*Client, 0, len(h.clients))
	for _, c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.Unlock()

	for _, c := range clients {
		c.close()
	}
}

type Client struct {
	id        string
	userID    string
	username  string
	avatarURL string

	conn *websocket.Conn
	hub  *Hub
	send chan Outbound
	done chan struct{}

	writeMu sync.Mutex
	closed  bool

	mu               sync.Mutex
	currentWorkspace string
	currentFile      string
	editing          *editingState

	closeOnce sync.Once
}

type editingState struct {
	WorkspaceID string
	ItemID      string
}

func (c *Client) Send(event string, data any, binary []byte) {
	select {
	case c.send <- Outbound{Event: event, Data: data, binary: binary}:
	case <-c.done:
	default:
		c.hub.log.Warn("ws send buffer full, dropping client", slog.String("socket", c.id))
		c.close()
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return

		case msg := <-c.send:
			var payload []byte
			messageType := websocket.BinaryMessage

			if msg.binary != nil {
				payload = frameBinary(msg.Event, msg.binary)
			} else {
				encoded, err := json.Marshal(struct {
					Event string `json:"event"`
					Data  any    `json:"data,omitempty"`
					AckID string `json:"ackId,omitempty"`
				}{msg.Event, msg.Data, msg.AckID})
				if err != nil {
					continue
				}
				payload = encoded
				messageType = websocket.TextMessage
			}

			if !c.write(messageType, payload) {
				return
			}

		case <-ticker.C:
			if !c.write(websocket.PingMessage, nil) {
				return
			}
		}
	}
}

func (c *Client) write(messageType int, payload []byte) bool {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	if c.closed {
		return false
	}
	if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return false
	}
	return c.conn.WriteMessage(messageType, payload) == nil
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		close(c.done)

		c.writeMu.Lock()
		c.closed = true
		_ = c.conn.Close()
		c.writeMu.Unlock()
	})
}
