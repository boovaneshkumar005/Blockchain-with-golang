package consensus

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"time"

	"blockchain/internal/block"
)

// ConsensusType represents the type of consensus mechanism
type ConsensusType string

const (
	ConsensusPoW ConsensusType = "pow"
	ConsensusPoS ConsensusType = "pos"
)

// Validator represents a PoS validator
type Validator struct {
	Address string
	Stake   int64
}

// Consensus handles both PoW and PoS consensus
type Consensus struct {
	Type              ConsensusType
	Difficulty        int
	TargetTime        time.Duration // Target time per block (e.g., 10 minutes)
	LastBlockTime     time.Time
	Validators        []*Validator
	TotalStake        int64
	MiningReward      int64
	MinerAddress      string
}

// NewConsensus creates a new consensus instance
func NewConsensus(consensusType ConsensusType, initialDifficulty int, targetTime time.Duration, miningReward int64, minerAddress string) *Consensus {
	return &Consensus{
		Type:          consensusType,
		Difficulty:    initialDifficulty,
		TargetTime:    targetTime,
		MiningReward:  miningReward,
		MinerAddress:  minerAddress,
		Validators:    []*Validator{},
		TotalStake:    0,
		LastBlockTime: time.Now(),
	}
}

// MineBlock performs mining based on consensus type
func (c *Consensus) MineBlock(b *block.Block) {
	if c.Type == ConsensusPoW {
		c.minePoW(b)
	} else {
		c.minePoS(b)
	}
}

// minePoW performs Proof of Work mining
func (c *Consensus) minePoW(b *block.Block) {
	targetPrefix := block.GetTargetPrefix(c.Difficulty)
	block.MineBlock(b, targetPrefix)
}

// minePoS performs Proof of Stake mining (simplified)
func (c *Consensus) minePoS(b *block.Block) {
	// In PoS, we select a validator based on stake weight
	// For simplicity, we'll use a deterministic selection based on block index
	if len(c.Validators) == 0 {
		// No validators, use PoW as fallback
		c.minePoW(b)
		return
	}

	// Select validator (simplified - in production use proper randomness)
	selectedValidator := c.selectValidator(b.Index)
	
	// For PoS, we still need to find a valid hash, but with lower difficulty
	// In a real PoS system, validators are chosen deterministically
	targetPrefix := block.GetTargetPrefix(c.Difficulty / 2) // Lower difficulty for PoS
	block.MineBlock(b, targetPrefix)
	
	// Store validator info in block (could use extra data field)
	_ = selectedValidator
}

// selectValidator selects a validator based on stake weight
func (c *Consensus) selectValidator(blockIndex int64) *Validator {
	if c.TotalStake == 0 {
		return nil
	}

	// Use block index as seed for deterministic selection
	seed := big.NewInt(blockIndex)
	seed.Mod(seed, big.NewInt(c.TotalStake))

	var cumulativeStake int64
	for _, validator := range c.Validators {
		cumulativeStake += validator.Stake
		if seed.Int64() < cumulativeStake {
			return validator
		}
	}

	return c.Validators[len(c.Validators)-1]
}

// AddValidator adds a validator to the PoS system
func (c *Consensus) AddValidator(address string, stake int64) {
	// Check if validator already exists
	for _, v := range c.Validators {
		if v.Address == address {
			v.Stake += stake
			c.TotalStake += stake
			return
		}
	}

	validator := &Validator{
		Address: address,
		Stake:   stake,
	}
	c.Validators = append(c.Validators, validator)
	c.TotalStake += stake
}

// AdjustDifficulty adjusts difficulty based on block mining time
func (c *Consensus) AdjustDifficulty(actualTime time.Duration) {
	if c.Type != ConsensusPoW {
		return // Only adjust difficulty for PoW
	}

	ratio := float64(actualTime) / float64(c.TargetTime)

	if ratio < 0.75 {
		// Blocks mined too fast, increase difficulty
		c.Difficulty++
	} else if ratio > 1.5 {
		// Blocks mined too slow, decrease difficulty
		if c.Difficulty > 1 {
			c.Difficulty--
		}
	}
}

// ValidateBlock validates a block based on consensus rules
func (c *Consensus) ValidateBlock(b *block.Block) bool {
	targetPrefix := block.GetTargetPrefix(c.Difficulty)
	hash := block.CalculateHash(b)
	
	// Check if hash meets difficulty requirement
	if !isValidHash(hash, targetPrefix) {
		return false
	}

	// Verify hash matches
	if hash != b.Hash {
		return false
	}

	return true
}

// isValidHash checks if hash meets difficulty requirement
func isValidHash(hash string, targetPrefix string) bool {
	return len(hash) >= len(targetPrefix) && hash[:len(targetPrefix)] == targetPrefix
}

// GetCumulativeDifficulty calculates cumulative difficulty for a chain
func GetCumulativeDifficulty(blocks []*block.Block) int64 {
	var total int64
	for _, b := range blocks {
		// Difficulty contribution: 2^difficulty
		total += int64(1 << uint(b.Difficulty))
	}
	return total
}

// GetValidatorWeight calculates total validator weight for PoS
func (c *Consensus) GetValidatorWeight(address string) int64 {
	for _, v := range c.Validators {
		if v.Address == address {
			return v.Stake
		}
	}
	return 0
}

// GenerateRandomSeed generates a random seed for validator selection
func GenerateRandomSeed() ([]byte, error) {
	seed := make([]byte, 32)
	_, err := rand.Read(seed)
	if err != nil {
		return nil, err
	}
	return seed, nil
}

// HashSeed hashes a seed value
func HashSeed(seed []byte) string {
	h := sha256.New()
	h.Write(seed)
	return hex.EncodeToString(h.Sum(nil))
}

