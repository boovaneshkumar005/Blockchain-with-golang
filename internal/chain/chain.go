package chain

import (
	"errors"
	"strconv"
	"sync"

	"blockchain/internal/block"
	"blockchain/internal/consensus"
	"blockchain/internal/transaction"
)

// Blockchain represents the blockchain
type Blockchain struct {
	mu        sync.RWMutex
	Blocks    []*block.Block
	UTXOSet   map[string]*transaction.UTXO // Key: "txId:outputIdx"
	Consensus *consensus.Consensus
}

// NewBlockchain creates a new blockchain with genesis block
func NewBlockchain(consensus *consensus.Consensus) *Blockchain {
	genesis := block.GenesisBlock()
	bc := &Blockchain{
		Blocks:    []*block.Block{genesis},
		UTXOSet:   make(map[string]*transaction.UTXO),
		Consensus: consensus,
	}
	return bc
}

// AddBlock adds a new block to the blockchain
func (bc *Blockchain) AddBlock(transactions []*transaction.Transaction) (*block.Block, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Get last block directly (we already have the lock)
	var lastBlock *block.Block
	if len(bc.Blocks) > 0 {
		lastBlock = bc.Blocks[len(bc.Blocks)-1]
	} else {
		return nil, errors.New("no blocks in chain")
	}

	// Validate transactions
	for _, tx := range transactions {
		if !tx.IsCoinbase() {
			if err := bc.ValidateTransaction(tx); err != nil {
				return nil, err
			}
		}
	}

	// Create new block
	newBlock := block.NewBlock(transactions, lastBlock, bc.Consensus.Difficulty)

	// Mine the block
	bc.Consensus.MineBlock(newBlock)

	// Validate the block (pass lastBlock to avoid deadlock)
	if err := bc.validateBlockInternal(newBlock, lastBlock); err != nil {
		return nil, err
	}

	// Add block to chain
	bc.Blocks = append(bc.Blocks, newBlock)

	// Update UTXO set
	bc.updateUTXOSet(transactions)

	return newBlock, nil
}

// ValidateBlock validates a block (public method, acquires lock)
func (bc *Blockchain) ValidateBlock(b *block.Block) error {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var lastBlock *block.Block
	if len(bc.Blocks) > 0 {
		lastBlock = bc.Blocks[len(bc.Blocks)-1]
	}

	return bc.validateBlockInternal(b, lastBlock)
}

// validateBlockInternal validates a block without acquiring lock
func (bc *Blockchain) validateBlockInternal(b *block.Block, lastBlock *block.Block) error {
	// Check if it's genesis block
	if b.Index == 0 {
		genesis := block.GenesisBlock()
		if b.Hash != genesis.Hash {
			return errors.New("invalid genesis block")
		}
		return nil
	}

	// Check index
	if lastBlock == nil || b.Index != lastBlock.Index+1 {
		return errors.New("invalid block index")
	}

	// Check lastHash
	if b.LastHash != lastBlock.Hash {
		return errors.New("invalid lastHash")
	}

	// Validate hash
	if !bc.Consensus.ValidateBlock(b) {
		return errors.New("invalid block hash or difficulty")
	}

	// Validate Merkle root
	merkleRoot := block.GenerateMerkleRoot(b.Transactions)
	if merkleRoot != b.MerkleRoot {
		return errors.New("invalid Merkle root")
	}

	// Validate transactions
	for _, tx := range b.Transactions {
		if !tx.IsCoinbase() {
			if err := bc.ValidateTransaction(tx); err != nil {
				return errors.New("invalid transaction: " + err.Error())
			}
		}
	}

	return nil
}

// ValidateChain validates the entire chain
func (bc *Blockchain) ValidateChain() error {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	// Validate genesis block
	genesis := block.GenesisBlock()
	if bc.Blocks[0].Hash != genesis.Hash {
		return errors.New("invalid genesis block")
	}

	// Validate each block
	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]

		// Check lastHash
		if currentBlock.LastHash != previousBlock.Hash {
			return errors.New("chain broken: invalid lastHash")
		}

		// Validate block
		if err := bc.ValidateBlock(currentBlock); err != nil {
			return err
		}
	}

	return nil
}

// ReplaceChain replaces the current chain with a new one if it's longer
func (bc *Blockchain) ReplaceChain(newBlocks []*block.Block) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Check if new chain is longer
	if len(newBlocks) <= len(bc.Blocks) {
		return errors.New("new chain is not longer")
	}

	// Validate new chain
	tempChain := &Blockchain{
		Blocks:    newBlocks,
		UTXOSet:   make(map[string]*transaction.UTXO),
		Consensus: bc.Consensus,
	}

	if err := tempChain.ValidateChain(); err != nil {
		return errors.New("new chain is invalid: " + err.Error())
	}

	// Check cumulative difficulty/weight
	if bc.Consensus.Type == consensus.ConsensusPoW {
		newDifficulty := consensus.GetCumulativeDifficulty(newBlocks)
		currentDifficulty := consensus.GetCumulativeDifficulty(bc.Blocks)
		if newDifficulty <= currentDifficulty {
			return errors.New("new chain has lower cumulative difficulty")
		}
	}

	// Replace chain
	bc.Blocks = newBlocks

	// Rebuild UTXO set
	bc.rebuildUTXOSet()

	return nil
}

// LastBlock returns the last block in the chain
func (bc *Blockchain) LastBlock() *block.Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if len(bc.Blocks) == 0 {
		return nil
	}
	return bc.Blocks[len(bc.Blocks)-1]
}

// GetBlock returns a block by index
func (bc *Blockchain) GetBlock(index int64) *block.Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if index < 0 || int(index) >= len(bc.Blocks) {
		return nil
	}
	return bc.Blocks[index]
}

// GetAllBlocks returns a copy of all blocks (thread-safe)
func (bc *Blockchain) GetAllBlocks() []*block.Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	blocks := make([]*block.Block, len(bc.Blocks))
	copy(blocks, bc.Blocks)
	return blocks
}

// GetBalance returns the balance for an address
func (bc *Blockchain) GetBalance(address string) int64 {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var balance int64
	for _, utxo := range bc.UTXOSet {
		if utxo.Output.Address == address {
			balance += utxo.Output.Amount
		}
	}
	return balance
}

// ValidateTransaction validates a transaction
func (bc *Blockchain) ValidateTransaction(tx *transaction.Transaction) error {
	// Verify signature
	valid, err := tx.Verify()
	if err != nil {
		return err
	}
	if !valid {
		return errors.New("invalid transaction signature")
	}

	// Check inputs
	var totalInput int64
	for _, input := range tx.Inputs {
		utxoKey := input.TxID + ":" + strconv.Itoa(input.OutputIdx)
		utxo, exists := bc.UTXOSet[utxoKey]
		if !exists {
			return errors.New("UTXO not found: " + utxoKey)
		}
		// Verify UTXO ownership - the transaction's From address must match UTXO owner
		if utxo.Output.Address != tx.From {
			return errors.New("UTXO ownership mismatch: UTXO belongs to " + utxo.Output.Address + " but transaction is from " + tx.From)
		}
		totalInput += utxo.Output.Amount
	}

	// Check outputs
	var totalOutput int64
	for _, output := range tx.Outputs {
		if output.Amount <= 0 {
			return errors.New("invalid output amount")
		}
		totalOutput += output.Amount
	}

	// Check balance
	if totalInput < totalOutput+tx.Fee {
		return errors.New("insufficient balance")
	}

	return nil
}

// updateUTXOSet updates the UTXO set after adding a block
func (bc *Blockchain) updateUTXOSet(transactions []*transaction.Transaction) {
	for _, tx := range transactions {
		// Remove spent UTXOs (inputs)
		for _, input := range tx.Inputs {
			utxoKey := input.TxID + ":" + strconv.Itoa(input.OutputIdx)
			delete(bc.UTXOSet, utxoKey)
		}

		// Add new UTXOs (outputs)
		for i, output := range tx.Outputs {
			utxo := &transaction.UTXO{
				TxID:      tx.ID,
				OutputIdx: i,
				Output:    output,
			}
			utxoKey := tx.ID + ":" + strconv.Itoa(i)
			bc.UTXOSet[utxoKey] = utxo
		}
	}
}

// rebuildUTXOSet rebuilds the UTXO set from all blocks
func (bc *Blockchain) rebuildUTXOSet() {
	bc.UTXOSet = make(map[string]*transaction.UTXO)

	for _, b := range bc.Blocks {
		for _, tx := range b.Transactions {
			// Remove spent UTXOs
			for _, input := range tx.Inputs {
				utxoKey := input.TxID + ":" + strconv.Itoa(input.OutputIdx)
				delete(bc.UTXOSet, utxoKey)
			}

			// Add new UTXOs
			for i, output := range tx.Outputs {
				utxo := &transaction.UTXO{
					TxID:      tx.ID,
					OutputIdx: i,
					Output:    output,
				}
				utxoKey := tx.ID + ":" + strconv.Itoa(i)
				bc.UTXOSet[utxoKey] = utxo
			}
		}
	}
}

// GetUTXOsForAddress returns all UTXOs for a given address
func (bc *Blockchain) GetUTXOsForAddress(address string) []*transaction.UTXO {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var utxos []*transaction.UTXO
	for _, utxo := range bc.UTXOSet {
		if utxo.Output.Address == address {
			utxos = append(utxos, utxo)
		}
	}
	return utxos
}

// CreateCoinbaseTransaction creates a coinbase transaction
func (bc *Blockchain) CreateCoinbaseTransaction(minerAddress string, fees int64) *transaction.Transaction {
	reward := bc.Consensus.MiningReward + fees
	output := &transaction.Output{
		Address: minerAddress,
		Amount:  reward,
	}

	tx := &transaction.Transaction{
		ID:        "",
		Inputs:    []*transaction.Input{},
		Outputs:   []*transaction.Output{output},
		From:      "",
		PublicKey: "",
		Signature: "",
		Amount:    reward,
		Fee:       0,
		Timestamp: 0,
	}

	// Calculate ID
	tx.ID = tx.CalculateID()
	return tx
}

