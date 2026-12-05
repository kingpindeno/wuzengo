package c2

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"wuzengo/pkg/models"
)

// WSHub manages WebSocket connections for agents and dashboard viewers.
type WSHub struct {
	mu       sync.RWMutex
	clients  map[string]*WSClient // deviceID -> client
	registry Registry
}

// WSClient represents a connected WebSocket client (agent).
type WSClient struct {
	deviceID string
	conn     *websocket.Conn
	send     chan []byte
	registry Registry
	hub      *WSHub
}

// NewWSHub creates a new WebSocket hub.
func NewWSHub(reg Registry) *WSHub {
	return &WSHub{
		clients:  make(map[string]*WSClient),
		registry: reg,
	}
}

// Register adds a new WebSocket client to the hub.
func (h *WSHub) Register(deviceID string, conn *websocket.Conn) *WSClient {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Close existing connection if any
	if existing, ok := h.clients[deviceID]; ok {
		close(existing.send)
		existing.conn.Close()
	}

	client := &WSClient{
		deviceID: deviceID,
		conn:     conn,
		send:     make(chan []byte, 256),
		registry: h.registry,
		hub:      h,
	}
	h.clients[deviceID] = client
	return client
}

// Unregister removes a WebSocket client from the hub.
func (h *WSHub) Unregister(deviceID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client, ok := h.clients[deviceID]; ok {
		close(client.send)
		client.conn.Close()
		delete(h.clients, deviceID)
	}
}

// SendCommand sends a command to a specific device via WebSocket.
func (h *WSHub) SendCommand(deviceID string, cmd *models.Command) error {
	h.mu.RLock()
	client, ok := h.clients[deviceID]
	h.mu.RUnlock()

	if !ok {
		return ErrDeviceNotFound
	}

	data, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	select {
	case client.send <- data:
		return nil
	default:
		// Channel full, client is slow - disconnect
		h.Unregister(deviceID)
		return ErrDeviceNotFound
	}
}

// BroadcastVNC broadcasts a VNC frame to all dashboard viewers.
// For now, we just log it. In the future, this would send to dashboard WebSocket clients.
func (h *WSHub) BroadcastVNC(frame *models.VNCFrame) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(frame)
	if err != nil {
		log.Error().Err(err).Msg("failed to marshal VNC frame")
		return
	}

	// Send to all connected clients (agents don't receive VNC, dashboard does)
	// For now, we just log. Dashboard WebSocket clients would be tracked separately.
	log.Debug().Str("device_id", frame.DeviceID).Int("width", frame.Width).Int("height", frame.Height).Msg("VNC frame broadcast")
	_ = data // Suppress unused variable warning for now
}

// GetClient returns the WSClient for a deviceID if connected.
func (h *WSHub) GetClient(deviceID string) (*WSClient, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.clients[deviceID]
	return client, ok
}

// ClientCount returns the number of connected clients.
func (h *WSHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ReadPump reads messages from the WebSocket connection.
func (c *WSClient) ReadPump(ctx context.Context) {
	defer func() {
		c.hub.Unregister(c.deviceID)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(1024 * 1024) // 1MB max message size
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Error().Err(err).Str("device_id", c.deviceID).Msg("websocket read error")
				}
				return
			}

			// Handle incoming messages from agent (VNC frames, heartbeats, etc.)
			c.handleMessage(message)
		}
	}
}

// WritePump writes messages to the WebSocket connection.
func (c *WSClient) WritePump(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-ctx.Done():
			c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Error().Err(err).Str("device_id", c.deviceID).Msg("websocket write error")
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage processes incoming messages from the agent.
func (c *WSClient) handleMessage(message []byte) {
	var msg map[string]any
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Error().Err(err).Str("device_id", c.deviceID).Msg("failed to unmarshal message")
		return
	}

	// Handle different message types
	if msgType, ok := msg["type"].(string); ok {
		switch msgType {
		case "heartbeat":
			// Update device last seen
			go func() {
				ctx := context.Background()
				device, err := c.registry.GetDevice(ctx, c.deviceID)
				if err == nil {
					device.LastSeen = time.Now().Unix()
					c.registry.UpdateDevice(ctx, device)
				}
			}()
		case "vnc_frame":
			// Handle VNC frame from agent (binary would be handled separately)
			log.Debug().Str("device_id", c.deviceID).Msg("received VNC frame via WS")
		default:
			log.Debug().Str("device_id", c.deviceID).Str("type", msgType).Msg("unknown message type")
		}
	}
}
