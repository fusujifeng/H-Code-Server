package session

import (
	"encoding/json"
	"log/slog"
)

type EventHandler struct {
	bufferHub *BufferHub
}

func NewEventHandler(bufferHub *BufferHub) *EventHandler {
	return &EventHandler{bufferHub: bufferHub}
}

func (h *EventHandler) HandleCommand(pairCode string, payload json.RawMessage) {
	slog.Info("command received", "pair_code", pairCode)
	h.bufferHub.Get(pairCode).Push(MessageItem{Type: "command", Payload: string(payload), Timestamp: 0})
}

func (h *EventHandler) HandleAIResponse(pairCode string, payload json.RawMessage) {
	slog.Info("ai response", "pair_code", pairCode)
	h.bufferHub.Get(pairCode).Push(MessageItem{Type: "ai_response", Payload: string(payload), Timestamp: 0})
}

func (h *EventHandler) HandleTodoUpdate(pairCode string, payload json.RawMessage) {
	slog.Info("todo update", "pair_code", pairCode)
	h.bufferHub.Get(pairCode).Push(MessageItem{Type: "todo_update", Payload: string(payload), Timestamp: 0})
}
