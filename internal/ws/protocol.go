package ws

import "encoding/json"

type WSMessage struct {
	Type       string          `json:"type"`
	PairCode   string          `json:"pair_code,omitempty"`
	ClientType string          `json:"client_type,omitempty"`
	Seq        int64           `json:"seq,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	Timestamp  int64           `json:"timestamp,omitempty"`
}

const (
	MsgTypeRegister   = "register"
	MsgTypeCommand    = "command"
	MsgTypeAIResponse = "ai_response"
	MsgTypeTodoUpdate = "todo_update"
	MsgTypeHeartbeat  = "heartbeat"
	MsgTypeAck        = "ack"
	MsgTypeError      = "error"
	MsgTypePairCode   = "pair_code"
	MsgTypePaired     = "paired"
	MsgTypeDisconnect = "disconnect"
)
