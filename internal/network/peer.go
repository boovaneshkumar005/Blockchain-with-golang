package network

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024 // 512KB
)

// Peer represents a connected peer
type Peer struct {
	ID       string
	Address  string
	Conn     *websocket.Conn
	Send     chan []byte
	mu       sync.Mutex
	IsActive bool
}

// NewPeer creates a new peer
func NewPeer(id string, address string, conn *websocket.Conn) *Peer {
	return &Peer{
		ID:       id,
		Address:  address,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		IsActive: true,
	}
}

// WritePump pumps messages from the send channel to the websocket connection
func (p *Peer) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		p.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-p.Send:
			p.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				p.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := p.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(p.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-p.Send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			p.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := p.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ReadPump pumps messages from the websocket connection to the handler
func (p *Peer) ReadPump(handler func(*Peer, []byte)) {
	defer func() {
		p.Conn.Close()
	}()

	p.Conn.SetReadDeadline(time.Now().Add(pongWait))
	p.Conn.SetReadLimit(maxMessageSize)
	p.Conn.SetPongHandler(func(string) error {
		p.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := p.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		handler(p, message)
	}
}

// SendMessage sends a message to the peer
func (p *Peer) SendMessage(msg *Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.IsActive {
		return nil
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	select {
	case p.Send <- data:
	default:
		log.Printf("peer %s send buffer full", p.ID)
	}

	return nil
}

// Close closes the peer connection
func (p *Peer) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.IsActive = false
	close(p.Send)
	p.Conn.Close()
}

