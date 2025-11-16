package network

import (
	"encoding/json"
)

// MessageType represents the type of network message
type MessageType string

const (
	MessageTypeNewBlock        MessageType = "NEW_BLOCK"
	MessageTypeNewTransaction  MessageType = "NEW_TRANSACTION"
	MessageTypeRequestChain    MessageType = "REQUEST_CHAIN"
	MessageTypeSendChain       MessageType = "SEND_CHAIN"
	MessageTypeRequestMempool  MessageType = "REQUEST_MEMPOOL"
	MessageTypeSendMempool     MessageType = "SEND_MEMPOOL"
	MessageTypePing            MessageType = "PING"
	MessageTypePong            MessageType = "PONG"
)

// Message represents a network message
type Message struct {
	Type    MessageType   `json:"type"`
	Payload interface{}   `json:"payload"`
	From    string        `json:"from"`
}

// Serialize converts message to JSON bytes
func (m *Message) Serialize() ([]byte, error) {
	return json.Marshal(m)
}

// DeserializeMessage creates message from JSON bytes
func DeserializeMessage(data []byte) (*Message, error) {
	var msg Message
	err := json.Unmarshal(data, &msg)
	return &msg, err
}

