package ws

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID         string
	ClientType string
	PairCode   string
	Conn       *websocket.Conn
	Hub        *Hub
	Send       chan []byte
	AliveAt    time.Time
}

func NewClient(id string, conn *websocket.Conn, hub *Hub) *Client {
	return &Client{
		ID:      id,
		Conn:    conn,
		Hub:     hub,
		Send:    make(chan []byte, 64),
		AliveAt: time.Now(),
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(65536)
	for {
		_, raw, err := c.Conn.ReadMessage()
		if err != nil {
			slog.Info("client disconnected", "id", c.ID, "error", err)
			break
		}
		var msg WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			slog.Warn("invalid message", "id", c.ID, "error", err)
			continue
		}
		switch msg.Type {
		case MsgTypeRegister:
			c.ClientType = msg.ClientType
			c.PairCode = msg.PairCode
			c.Hub.handleRegister(c)
			continue
		case MsgTypeHeartbeat:
			c.AliveAt = time.Now()
			c.Send <- mustMarshal(WSMessage{Type: MsgTypeHeartbeat})
			continue
		case MsgTypeCommand:
			if c.ClientType == "phone" && c.PairCode != "" {
				c.Hub.BroadcastToDesktop(c.PairCode, msg)
			}
		case MsgTypeAIResponse, MsgTypeTodoUpdate:
			if c.ClientType == "desktop" && c.PairCode != "" {
				c.Hub.BroadcastToPhone(c.PairCode, msg)
			}
		case MsgTypeAck:
			c.Hub.HandleAck(c, msg)
		}
		c.AliveAt = time.Now()
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(time.Duration(c.Hub.HeartbeatInterval) * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			if time.Since(c.AliveAt).Seconds() > float64(c.Hub.HeartbeatTimeout) {
				slog.Info("heartbeat timeout", "id", c.ID)
				return
			}
		}
	}
}

func mustMarshal(v interface{}) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}
