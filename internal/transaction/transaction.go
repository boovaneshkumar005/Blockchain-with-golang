package transaction

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"time"
)

// Transaction represents a blockchain transaction
type Transaction struct {
	ID        string    `json:"id"`
	Inputs    []*Input  `json:"inputs"`
	Outputs   []*Output `json:"outputs"`
	From      string    `json:"from"`      // Public key address
	PublicKey string    `json:"publicKey"` // Public key (hex encoded) for verification
	Signature string    `json:"signature"` // ECDSA signature
	Amount    int64     `json:"amount"`
	Fee       int64     `json:"fee"`
	Timestamp int64     `json:"timestamp"`
}

// Input represents a UTXO input (reference to previous output)
type Input struct {
	TxID      string `json:"txId"`      // Transaction ID that created this UTXO
	OutputIdx int    `json:"outputIdx"` // Index of output in that transaction
	Signature string `json:"signature"` // Signature proving ownership
}

// Output represents a UTXO output
type Output struct {
	Address string `json:"address"` // Recipient address
	Amount  int64  `json:"amount"`  // Amount in this output
}

// UTXO represents an unspent transaction output
type UTXO struct {
	TxID      string
	OutputIdx int
	Output    *Output
}

// NewTransaction creates a new transaction
func NewTransaction(from string, publicKey string, to string, amount int64, fee int64, inputs []*Input, outputs []*Output) *Transaction {
	tx := &Transaction{
		Inputs:    inputs,
		Outputs:   outputs,
		From:      from,
		PublicKey: publicKey,
		Amount:    amount,
		Fee:       fee,
		Timestamp: time.Now().Unix(),
	}

	// Calculate transaction ID
	tx.ID = tx.CalculateID()

	return tx
}

// CalculateID computes the transaction ID (hash of transaction data)
func (tx *Transaction) CalculateID() string {
	txCopy := *tx
	txCopy.Signature = ""
	txBytes, _ := json.Marshal(txCopy)
	h := sha256.New()
	h.Write(txBytes)
	return hex.EncodeToString(h.Sum(nil))
}

// Sign signs the transaction with the private key
func (tx *Transaction) Sign(privateKey *ecdsa.PrivateKey) error {
	txCopy := *tx
	txCopy.Signature = ""
	txBytes, _ := json.Marshal(txCopy)
	hash := sha256.Sum256(txBytes)

	r, s, err := ecdsa.Sign(rand.Reader, privateKey, hash[:])
	if err != nil {
		return err
	}

	// Pad r and s to 32 bytes each for consistent encoding
	rBytes := make([]byte, 32)
	sBytes := make([]byte, 32)
	r.FillBytes(rBytes)
	s.FillBytes(sBytes)

	signatureBytes := append(rBytes, sBytes...)
	tx.Signature = hex.EncodeToString(signatureBytes)
	return nil
}

// Verify verifies the transaction signature
func (tx *Transaction) Verify() (bool, error) {
	if tx.Signature == "" {
		return false, nil
	}

	if tx.PublicKey == "" {
		return false, nil
	}

	txCopy := *tx
	txCopy.Signature = ""
	txBytes, _ := json.Marshal(txCopy)
	hash := sha256.Sum256(txBytes)

	signatureBytes, err := hex.DecodeString(tx.Signature)
	if err != nil {
		return false, err
	}

	if len(signatureBytes) < 64 {
		return false, nil
	}

	// Extract r and s from signature (may be variable length)
	rBytes := signatureBytes[:len(signatureBytes)/2]
	sBytes := signatureBytes[len(signatureBytes)/2:]

	r := new(big.Int).SetBytes(rBytes)
	s := new(big.Int).SetBytes(sBytes)

	// Decode public key
	publicKeyBytes, err := hex.DecodeString(tx.PublicKey)
	if err != nil {
		return false, err
	}

	// Unmarshal public key using ECDH
	ecdhPubKey, err := ecdh.P256().NewPublicKey(publicKeyBytes)
	if err != nil {
		return false, nil
	}

	// Convert ECDH to ECDSA
	ecdhBytes := ecdhPubKey.Bytes()
	if len(ecdhBytes) != 65 || ecdhBytes[0] != 0x04 {
		return false, nil
	}

	// Extract X and Y coordinates
	x := new(big.Int).SetBytes(ecdhBytes[1:33])
	y := new(big.Int).SetBytes(ecdhBytes[33:65])

	pubKey := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}

	// Verify signature
	valid := ecdsa.Verify(pubKey, hash[:], r, s)
	return valid, nil
}

// IsCoinbase checks if this is a coinbase transaction
func (tx *Transaction) IsCoinbase() bool {
	return len(tx.Inputs) == 0 && len(tx.Outputs) > 0
}

// Serialize converts transaction to JSON bytes
func (tx *Transaction) Serialize() ([]byte, error) {
	return json.Marshal(tx)
}

// DeserializeTransaction creates transaction from JSON bytes
func DeserializeTransaction(data []byte) (*Transaction, error) {
	var tx Transaction
	err := json.Unmarshal(data, &tx)
	return &tx, err
}
