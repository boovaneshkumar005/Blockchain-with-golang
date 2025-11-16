package mempool

import (
	"errors"
	"sync"
	"time"

	"blockchain/internal/transaction"
)

// Mempool stores pending transactions
type Mempool struct {
	mu           sync.RWMutex
	transactions map[string]*transaction.Transaction
	maxSize      int
}

// NewMempool creates a new mempool
func NewMempool(maxSize int) *Mempool {
	return &Mempool{
		transactions: make(map[string]*transaction.Transaction),
		maxSize:      maxSize,
	}
}

// AddTransaction adds a transaction to the mempool
func (mp *Mempool) AddTransaction(tx *transaction.Transaction) error {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	// Check if already exists
	if _, exists := mp.transactions[tx.ID]; exists {
		return errors.New("transaction already in mempool")
	}

	// Check size limit
	if len(mp.transactions) >= mp.maxSize {
		return errors.New("mempool is full")
	}

	// Validate signature
	valid, err := tx.Verify()
	if err != nil {
		return err
	}
	if !valid {
		return errors.New("invalid transaction signature")
	}

	// Add transaction
	mp.transactions[tx.ID] = tx
	return nil
}

// GetTransaction returns a transaction by ID
func (mp *Mempool) GetTransaction(txID string) *transaction.Transaction {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	return mp.transactions[txID]
}

// RemoveTransaction removes a transaction from the mempool
func (mp *Mempool) RemoveTransaction(txID string) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	delete(mp.transactions, txID)
}

// RemoveTransactions removes multiple transactions
func (mp *Mempool) RemoveTransactions(txIDs []string) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	for _, txID := range txIDs {
		delete(mp.transactions, txID)
	}
}

// GetTransactions returns all transactions in the mempool
func (mp *Mempool) GetTransactions() []*transaction.Transaction {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	transactions := make([]*transaction.Transaction, 0, len(mp.transactions))
	for _, tx := range mp.transactions {
		transactions = append(transactions, tx)
	}
	return transactions
}

// GetTransactionIDs returns all transaction IDs
func (mp *Mempool) GetTransactionIDs() []string {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	ids := make([]string, 0, len(mp.transactions))
	for id := range mp.transactions {
		ids = append(ids, id)
	}
	return ids
}

// Size returns the number of transactions in the mempool
func (mp *Mempool) Size() int {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	return len(mp.transactions)
}

// Clear clears all transactions from the mempool
func (mp *Mempool) Clear() {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	mp.transactions = make(map[string]*transaction.Transaction)
}

// HasTransaction checks if a transaction exists in the mempool
func (mp *Mempool) HasTransaction(txID string) bool {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	_, exists := mp.transactions[txID]
	return exists
}

// CleanupOldTransactions removes transactions older than maxAge
func (mp *Mempool) CleanupOldTransactions(maxAge time.Duration) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	now := time.Now().Unix()
	for id, tx := range mp.transactions {
		if time.Unix(tx.Timestamp, 0).Add(maxAge).Before(time.Unix(now, 0)) {
			delete(mp.transactions, id)
		}
	}
}

