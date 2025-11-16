package block

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	"blockchain/internal/transaction"
)

// Block represents a block in the blockchain
type Block struct {
	Index        int64                      `json:"index"`
	Timestamp    int64                      `json:"timestamp"`
	Hash         string                     `json:"hash"`
	LastHash     string                     `json:"lastHash"`
	MerkleRoot   string                     `json:"merkleRoot"`
	Nonce        int64                      `json:"nonce"`
	Difficulty   int                        `json:"difficulty"`
	Transactions []*transaction.Transaction `json:"transactions"`
}

// NewBlock creates a new block with the given transactions
func NewBlock(transactions []*transaction.Transaction, lastBlock *Block, difficulty int) *Block {
	block := &Block{
		Index:        lastBlock.Index + 1,
		Timestamp:    time.Now().Unix(),
		LastHash:     lastBlock.Hash,
		Difficulty:   difficulty,
		Transactions: transactions,
	}

	block.MerkleRoot = GenerateMerkleRoot(transactions)
	block.Hash = CalculateHash(block)

	return block
}

// GenesisBlock creates the first block in the blockchain
func GenesisBlock() *Block {
	block := &Block{
		Index:        0,
		Timestamp:    0,
		LastHash:     "0",
		MerkleRoot:   "",
		Nonce:        0,
		Difficulty:   2,
		Transactions: []*transaction.Transaction{},
	}

	block.Hash = CalculateHash(block)
	return block
}

// CalculateHash computes the SHA256 hash of a block
func CalculateHash(block *Block) string {
	record := strconv.FormatInt(block.Index, 10) +
		strconv.FormatInt(block.Timestamp, 10) +
		block.LastHash +
		block.MerkleRoot +
		strconv.FormatInt(block.Nonce, 10) +
		strconv.FormatInt(int64(block.Difficulty), 10)

	h := sha256.New()
	h.Write([]byte(record))
	hashed := h.Sum(nil)
	return hex.EncodeToString(hashed)
}

// GenerateMerkleRoot computes the Merkle root from transactions
func GenerateMerkleRoot(transactions []*transaction.Transaction) string {
	if len(transactions) == 0 {
		return ""
	}

	// Convert transactions to hashes
	txHashes := make([]string, len(transactions))
	for i, tx := range transactions {
		txBytes, _ := json.Marshal(tx)
		h := sha256.New()
		h.Write(txBytes)
		txHashes[i] = hex.EncodeToString(h.Sum(nil))
	}

	// Build Merkle tree
	for len(txHashes) > 1 {
		var nextLevel []string
		for i := 0; i < len(txHashes); i += 2 {
			var combined string
			if i+1 < len(txHashes) {
				combined = txHashes[i] + txHashes[i+1]
			} else {
				// Odd number of hashes, duplicate the last one
				combined = txHashes[i] + txHashes[i]
			}
			h := sha256.New()
			h.Write([]byte(combined))
			nextLevel = append(nextLevel, hex.EncodeToString(h.Sum(nil)))
		}
		txHashes = nextLevel
	}

	return txHashes[0]
}

// MineBlock performs Proof of Work mining
func MineBlock(block *Block, targetPrefix string) {
	block.Nonce = 0
	for {
		block.Hash = CalculateHash(block)
		if isValidHash(block.Hash, targetPrefix) {
			break
		}
		block.Nonce++
	}
}

// isValidHash checks if hash meets difficulty requirement
func isValidHash(hash string, targetPrefix string) bool {
	return len(hash) >= len(targetPrefix) && hash[:len(targetPrefix)] == targetPrefix
}

// GetTargetPrefix returns the target prefix based on difficulty
func GetTargetPrefix(difficulty int) string {
	prefix := ""
	for i := 0; i < difficulty; i++ {
		prefix += "0"
	}
	return prefix
}

// Serialize converts block to JSON bytes
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock creates block from JSON bytes
func DeserializeBlock(data []byte) (*Block, error) {
	var block Block
	err := json.Unmarshal(data, &block)
	return &block, err
}

