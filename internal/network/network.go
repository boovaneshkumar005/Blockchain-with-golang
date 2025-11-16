package network

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"blockchain/internal/block"
	"blockchain/internal/chain"
	"blockchain/internal/mempool"
	"blockchain/internal/transaction"

	"github.com/gorilla/websocket"
)

// Network handles P2P networking
type Network struct {
	mu          sync.RWMutex
	peers       map[string]*Peer
	nodeID      string
	nodeAddress string
	blockchain  *chain.Blockchain
	mempool     *mempool.Mempool
	upgrader    websocket.Upgrader
}

// NewNetwork creates a new network instance
func NewNetwork(nodeID string, nodeAddress string, blockchain *chain.Blockchain, mempool *mempool.Mempool) *Network {
	return &Network{
		peers:       make(map[string]*Peer),
		nodeID:      nodeID,
		nodeAddress: nodeAddress,
		blockchain:  blockchain,
		mempool:     mempool,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
		},
	}
}

// Start starts the P2P server
func (n *Network) Start(port string) {
	http.HandleFunc("/ws", n.handleWebSocket)
	log.Printf("P2P server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// handleWebSocket handles incoming WebSocket connections
func (n *Network) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := n.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}

	peerID := r.RemoteAddr
	peer := NewPeer(peerID, r.RemoteAddr, conn)

	n.mu.Lock()
	n.peers[peerID] = peer
	n.mu.Unlock()

	log.Printf("Peer connected: %s", peerID)

	go peer.WritePump()
	go peer.ReadPump(n.handleMessage)

	// Send current chain length to new peer
	n.sendChainLength(peer)
}

// handleMessage handles incoming messages from peers
func (n *Network) handleMessage(peer *Peer, data []byte) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("error unmarshaling message: %v", err)
		return
	}

	log.Printf("Received message type: %s from %s", msg.Type, peer.ID)

	switch msg.Type {
	case MessageTypeNewBlock:
		n.handleNewBlock(peer, msg.Payload)
	case MessageTypeNewTransaction:
		n.handleNewTransaction(peer, msg.Payload)
	case MessageTypeRequestChain:
		n.handleRequestChain(peer)
	case MessageTypeSendChain:
		n.handleSendChain(peer, msg.Payload)
	case MessageTypeRequestMempool:
		n.handleRequestMempool(peer)
	case MessageTypeSendMempool:
		n.handleSendMempool(peer, msg.Payload)
	case MessageTypePing:
		n.sendPong(peer)
	}
}

// BroadcastBlock broadcasts a new block to all peers
func (n *Network) BroadcastBlock(b *block.Block) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	blockData, err := json.Marshal(b)
	if err != nil {
		log.Printf("error marshaling block: %v", err)
		return
	}

	msg := &Message{
		Type:    MessageTypeNewBlock,
		Payload: json.RawMessage(blockData),
		From:    n.nodeID,
	}

	for _, peer := range n.peers {
		if peer.IsActive {
			peer.SendMessage(msg)
		}
	}
}

// BroadcastTransaction broadcasts a new transaction to all peers
func (n *Network) BroadcastTransaction(tx *transaction.Transaction) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	txData, err := json.Marshal(tx)
	if err != nil {
		log.Printf("error marshaling transaction: %v", err)
		return
	}

	msg := &Message{
		Type:    MessageTypeNewTransaction,
		Payload: json.RawMessage(txData),
		From:    n.nodeID,
	}

	for _, peer := range n.peers {
		if peer.IsActive {
			peer.SendMessage(msg)
		}
	}
}

// ConnectToPeer connects to a peer
func (n *Network) ConnectToPeer(address string) error {
	url := "ws://" + address + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return err
	}

	peerID := address
	peer := NewPeer(peerID, address, conn)

	n.mu.Lock()
	n.peers[peerID] = peer
	n.mu.Unlock()

	log.Printf("Connected to peer: %s", address)

	go peer.WritePump()
	go peer.ReadPump(n.handleMessage)

	// Request chain from new peer
	n.requestChain(peer)

	return nil
}

// GetPeers returns all connected peers
func (n *Network) GetPeers() []string {
	n.mu.RLock()
	defer n.mu.RUnlock()

	peers := make([]string, 0, len(n.peers))
	for _, peer := range n.peers {
		if peer.IsActive {
			peers = append(peers, peer.Address)
		}
	}
	return peers
}

// handleNewBlock handles a new block from a peer
func (n *Network) handleNewBlock(peer *Peer, payload interface{}) {
	blockData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshaling block payload: %v", err)
		return
	}

	var b block.Block
	if err := json.Unmarshal(blockData, &b); err != nil {
		log.Printf("error unmarshaling block: %v", err)
		return
	}

	// Validate and add block
	if err := n.blockchain.ValidateBlock(&b); err != nil {
		log.Printf("invalid block received: %v", err)
		return
	}

	lastBlock := n.blockchain.LastBlock()
	if b.Index == lastBlock.Index+1 && b.LastHash == lastBlock.Hash {
		// Add block
		n.blockchain.AddBlock(b.Transactions)
		log.Printf("Added new block from peer: %s", peer.ID)
	} else if b.Index > lastBlock.Index {
		// Request full chain
		n.requestChain(peer)
	}
}

// handleNewTransaction handles a new transaction from a peer
func (n *Network) handleNewTransaction(peer *Peer, payload interface{}) {
	txData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshaling transaction payload: %v", err)
		return
	}

	var tx transaction.Transaction
	if err := json.Unmarshal(txData, &tx); err != nil {
		log.Printf("error unmarshaling transaction: %v", err)
		return
	}

	// Add to mempool
	if err := n.mempool.AddTransaction(&tx); err != nil {
		log.Printf("error adding transaction to mempool: %v", err)
		return
	}

	log.Printf("Added new transaction from peer: %s", peer.ID)
}

// handleRequestChain handles a chain request
func (n *Network) handleRequestChain(peer *Peer) {
	blocks := n.blockchain.GetAllBlocks()
	blocksData, err := json.Marshal(blocks)
	if err != nil {
		log.Printf("error marshaling blocks: %v", err)
		return
	}

	msg := &Message{
		Type:    MessageTypeSendChain,
		Payload: json.RawMessage(blocksData),
		From:    n.nodeID,
	}

	peer.SendMessage(msg)
}

// handleSendChain handles a chain response
func (n *Network) handleSendChain(peer *Peer, payload interface{}) {
	blocksData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshaling chain payload: %v", err)
		return
	}

	var blocks []*block.Block
	if err := json.Unmarshal(blocksData, &blocks); err != nil {
		log.Printf("error unmarshaling blocks: %v", err)
		return
	}

	// Replace chain if longer
	if err := n.blockchain.ReplaceChain(blocks); err != nil {
		log.Printf("error replacing chain: %v", err)
		return
	}

	log.Printf("Chain replaced from peer: %s", peer.ID)
}

// handleRequestMempool handles a mempool request
func (n *Network) handleRequestMempool(peer *Peer) {
	transactions := n.mempool.GetTransactions()
	txData, err := json.Marshal(transactions)
	if err != nil {
		log.Printf("error marshaling mempool: %v", err)
		return
	}

	msg := &Message{
		Type:    MessageTypeSendMempool,
		Payload: json.RawMessage(txData),
		From:    n.nodeID,
	}

	peer.SendMessage(msg)
}

// handleSendMempool handles a mempool response
func (n *Network) handleSendMempool(peer *Peer, payload interface{}) {
	txData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("error marshaling mempool payload: %v", err)
		return
	}

	var transactions []*transaction.Transaction
	if err := json.Unmarshal(txData, &transactions); err != nil {
		log.Printf("error unmarshaling transactions: %v", err)
		return
	}

	// Add transactions to mempool
	for _, tx := range transactions {
		n.mempool.AddTransaction(tx)
	}

	log.Printf("Mempool synced from peer: %s", peer.ID)
}

// requestChain requests the full chain from a peer
func (n *Network) requestChain(peer *Peer) {
	msg := &Message{
		Type: MessageTypeRequestChain,
		From: n.nodeID,
	}
	peer.SendMessage(msg)
}

// sendChainLength sends the current chain length to a peer
func (n *Network) sendChainLength(peer *Peer) {
	lastBlock := n.blockchain.LastBlock()
	msg := &Message{
		Type:    MessageTypePing,
		Payload: map[string]interface{}{"chainLength": lastBlock.Index},
		From:    n.nodeID,
	}
	peer.SendMessage(msg)
}

// sendPong sends a pong message
func (n *Network) sendPong(peer *Peer) {
	msg := &Message{
		Type: MessageTypePong,
		From: n.nodeID,
	}
	peer.SendMessage(msg)
}
