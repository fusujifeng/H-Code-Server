package ws

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"h-code-server/config"
	"h-code-server/internal/pair"
	"h-code-server/internal/session"
)

type Hub struct {
	mu                sync.RWMutex
	clients           map[*Client]bool
	pairCodeMap       map[string]map[string]*Client
	pairMgr           *pair.PairManager
	bufferHub         *session.BufferHub
	HeartbeatInterval int
	HeartbeatTimeout  int
	Register          chan *Client
	Unregister        chan *Client
	lastAck           map[string]int64
}

func NewHub(cfg *config.Config, pairMgr *pair.PairManager) *Hub {
	return &Hub{
		clients:           make(map[*Client]bool),
		pairCodeMap:       make(map[string]map[string]*Client),
		pairMgr:           pairMgr,
		bufferHub:         session.NewBufferHub(cfg.Buffer.MaxSize, time.Duration(cfg.Buffer.MessageTTLSeconds)*time.Second),
		HeartbeatInterval: cfg.Websocket.HeartbeatInterval,
		HeartbeatTimeout:  cfg.Websocket.HeartbeatTimeout,
		Register:          make(chan *Client),
		Unregister:        make(chan *Client),
		lastAck:           make(map[string]int64),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.Register:
			h.mu.Lock()
			h.clients[c] = true
			if c.ClientType == "desktop" && c.PairCode == "" {
				code := h.pairMgr.GenerateCode(c.ID)
				c.PairCode = code
				c.ClientType = "desktop"
				h.pairCodeMap[code] = map[string]*Client{"desktop": c}
				c.Send <- mustMarshal(WSMessage{
					Type:    MsgTypePairCode,
					Payload: json.RawMessage(`"` + code + `"`),
				})
				slog.Info("desktop registered", "id", c.ID, "pair_code", code)
			} else if c.ClientType == "phone" && c.PairCode != "" {
				_, ok := h.pairMgr.ValidateCode(c.ID, c.PairCode)
				if ok {
					if room, exists := h.pairCodeMap[c.PairCode]; exists {
						room["phone"] = c
						c.Send <- mustMarshal(WSMessage{Type: MsgTypePaired})
						if lastSeq := h.lastAck[c.PairCode]; lastSeq > 0 {
							msgs := h.bufferHub.Get(c.PairCode).GetSince(lastSeq)
							for _, m := range msgs {
								c.Send <- mustMarshal(WSMessage{
									Type:      m.Type,
									Seq:       m.Seq,
									Payload:   json.RawMessage(m.Payload),
									Timestamp: m.Timestamp,
								})
							}
						}
						slog.Info("phone paired", "pair_code", c.PairCode)
					} else {
						c.Send <- mustMarshal(WSMessage{Type: MsgTypeError, Payload: json.RawMessage(`"room not found"`)})
					}
				} else {
					c.Send <- mustMarshal(WSMessage{Type: MsgTypeError, Payload: json.RawMessage(`"invalid or expired pair code"`)})
				}
			}
			h.mu.Unlock()
		case c := <-h.Unregister:
			h.mu.Lock()
			delete(h.clients, c)
			if c.PairCode != "" {
				room := h.pairCodeMap[c.PairCode]
				if room != nil {
					delete(room, c.ClientType)
					otherKey := "desktop"
					if c.ClientType == "desktop" {
						otherKey = "phone"
					}
					if other, ok := room[otherKey]; ok {
						other.Send <- mustMarshal(WSMessage{Type: MsgTypeDisconnect, Payload: json.RawMessage(`"` + c.ClientType + `"`)})
					}
					if len(room) == 0 {
						delete(h.pairCodeMap, c.PairCode)
						h.bufferHub.Remove(c.PairCode)
						h.pairMgr.RemoveCode(c.PairCode)
					}
				}
			}
			close(c.Send)
			h.mu.Unlock()
		}
	}
}

func (h *Hub) handleRegister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if c.ClientType == "desktop" && c.PairCode == "" {
		code := h.pairMgr.GenerateCode(c.ID)
		c.PairCode = code
		c.ClientType = "desktop"
		h.pairCodeMap[code] = map[string]*Client{"desktop": c}
		c.Send <- mustMarshal(WSMessage{
			Type:    MsgTypePairCode,
			Payload: json.RawMessage(`"` + code + `"`),
		})
		slog.Info("desktop registered", "id", c.ID, "pair_code", code)
	} else if c.ClientType == "phone" && c.PairCode != "" {
		_, ok := h.pairMgr.ValidateCode(c.ID, c.PairCode)
		if ok {
			if room, exists := h.pairCodeMap[c.PairCode]; exists {
				room["phone"] = c
				c.Send <- mustMarshal(WSMessage{Type: MsgTypePaired})
				if lastSeq := h.lastAck[c.PairCode]; lastSeq > 0 {
					msgs := h.bufferHub.Get(c.PairCode).GetSince(lastSeq)
					for _, m := range msgs {
						c.Send <- mustMarshal(WSMessage{
							Type:      m.Type,
							Seq:       m.Seq,
							Payload:   json.RawMessage(m.Payload),
							Timestamp: m.Timestamp,
						})
					}
				}
				slog.Info("phone paired", "pair_code", c.PairCode)
			} else {
				c.Send <- mustMarshal(WSMessage{Type: MsgTypeError, Payload: json.RawMessage(`"room not found"`)})
			}
		} else {
			c.Send <- mustMarshal(WSMessage{Type: MsgTypeError, Payload: json.RawMessage(`"invalid or expired pair code"`)})
		}
	}
}

func (h *Hub) BroadcastToDesktop(pairCode string, msg WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	h.bufferHub.Get(pairCode).Push(session.MessageItem{Type: msg.Type, Payload: string(msg.Payload), Timestamp: time.Now().Unix()})
	if room, ok := h.pairCodeMap[pairCode]; ok {
		if desktop, ok := room["desktop"]; ok {
			data := mustMarshal(msg)
			select {
			case desktop.Send <- data:
			default:
			}
		}
	}
}

func (h *Hub) BroadcastToPhone(pairCode string, msg WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	h.bufferHub.Get(pairCode).Push(session.MessageItem{Type: msg.Type, Payload: string(msg.Payload), Timestamp: time.Now().Unix()})
	if room, ok := h.pairCodeMap[pairCode]; ok {
		if phone, ok := room["phone"]; ok {
			data := mustMarshal(msg)
			select {
			case phone.Send <- data:
			default:
			}
		}
	}
}

func (h *Hub) HandleAck(c *Client, msg WSMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if msg.Seq > h.lastAck[c.PairCode] {
		h.lastAck[c.PairCode] = msg.Seq
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func (h *Hub) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Error("upgrade failed", "error", err)
		return
	}
	client := NewClient(fmt.Sprintf("%d", time.Now().UnixNano()), conn, h)
	go client.ReadPump()
	go client.WritePump()
	h.Register <- client
}
