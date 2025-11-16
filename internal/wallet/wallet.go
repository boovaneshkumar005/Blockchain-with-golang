package wallet

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
)

// Wallet represents a cryptocurrency wallet
type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  *ecdsa.PublicKey
	Address    string
}

// NewWallet creates a new wallet with a key pair
func NewWallet() (*Wallet, error) {
	curve := elliptic.P256()
	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, err
	}

	publicKey := &privateKey.PublicKey
	address := generateAddress(publicKey)

	return &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    address,
	}, nil
}

// generateAddress creates an address from a public key using double SHA256
func generateAddress(publicKey *ecdsa.PublicKey) string {
	// Serialize public key using ECDH format
	pubKeyBytes := marshalPublicKey(publicKey)

	// First SHA256
	firstHash := sha256.Sum256(pubKeyBytes)

	// Second SHA256 (double SHA256 for security)
	secondHash := sha256.Sum256(firstHash[:])

	// Take first 20 bytes (similar to RIPEMD160 output length)
	addressBytes := secondHash[:20]

	// Return hex encoded address
	return hex.EncodeToString(addressBytes)
}

// marshalPublicKey converts ECDSA public key to bytes using ECDH format
func marshalPublicKey(pubKey *ecdsa.PublicKey) []byte {
	// Convert ECDSA public key to ECDH format
	ecdhPubKey, err := pubKeyToECDH(pubKey)
	if err != nil {
		// Fallback: manual marshaling (0x04 || X || Y)
		pubKeyBytes := make([]byte, 1+32+32)
		pubKeyBytes[0] = 0x04 // uncompressed point
		pubKey.X.FillBytes(pubKeyBytes[1:33])
		pubKey.Y.FillBytes(pubKeyBytes[33:65])
		return pubKeyBytes
	}
	return ecdhPubKey.Bytes()
}

// pubKeyToECDH converts ECDSA public key to ECDH public key
func pubKeyToECDH(pubKey *ecdsa.PublicKey) (*ecdh.PublicKey, error) {
	// Marshal to bytes first
	pubKeyBytes := make([]byte, 1+32+32)
	pubKeyBytes[0] = 0x04 // uncompressed
	pubKey.X.FillBytes(pubKeyBytes[1:33])
	pubKey.Y.FillBytes(pubKeyBytes[33:65])

	// Create ECDH public key
	return ecdh.P256().NewPublicKey(pubKeyBytes)
}

// PublicKeyFromAddress attempts to recover public key from address
// Note: This is a simplified version. In production, you'd need to store public keys.
func PublicKeyFromAddress(address string) (*ecdsa.PublicKey, error) {
	// This is a placeholder - in a real system, you'd need a mapping
	// For now, we'll use a different approach: store public keys separately
	return nil, errors.New("public key recovery from address not implemented - use address mapping")
}

// GetPublicKeyBytes returns the public key as bytes
func (w *Wallet) GetPublicKeyBytes() []byte {
	return marshalPublicKey(w.PublicKey)
}

// GetPublicKeyString returns the public key as hex string
func (w *Wallet) GetPublicKeyString() string {
	return hex.EncodeToString(w.GetPublicKeyBytes())
}

// GetPrivateKeyBytes returns the private key as bytes
func (w *Wallet) GetPrivateKeyBytes() []byte {
	return w.PrivateKey.D.Bytes()
}

// GetPrivateKeyString returns the private key as hex string
func (w *Wallet) GetPrivateKeyString() string {
	return hex.EncodeToString(w.GetPrivateKeyBytes())
}

// AddressFromPublicKey generates an address from a public key string
func AddressFromPublicKey(publicKeyStr string) (string, error) {
	publicKeyBytes, err := hex.DecodeString(publicKeyStr)
	if err != nil {
		return "", err
	}

	// Unmarshal using ECDH
	publicKey, err := unmarshalPublicKey(publicKeyBytes)
	if err != nil {
		return "", err
	}

	return generateAddress(publicKey), nil
}

// unmarshalPublicKey converts bytes to ECDSA public key using ECDH
func unmarshalPublicKey(pubKeyBytes []byte) (*ecdsa.PublicKey, error) {
	// Create ECDH public key
	ecdhPubKey, err := ecdh.P256().NewPublicKey(pubKeyBytes)
	if err != nil {
		return nil, errors.New("invalid public key format")
	}

	// Convert ECDH to ECDSA
	ecdhBytes := ecdhPubKey.Bytes()
	if len(ecdhBytes) != 65 || ecdhBytes[0] != 0x04 {
		return nil, errors.New("invalid public key format")
	}

	// Extract X and Y coordinates
	x := new(big.Int).SetBytes(ecdhBytes[1:33])
	y := new(big.Int).SetBytes(ecdhBytes[33:65])

	return &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}, nil
}

// WalletFromPrivateKey creates a wallet from an existing private key
func WalletFromPrivateKey(privateKeyStr string) (*Wallet, error) {
	privateKeyBytes, err := hex.DecodeString(privateKeyStr)
	if err != nil {
		return nil, err
	}

	curve := elliptic.P256()
	privateKey := new(ecdsa.PrivateKey)
	privateKey.Curve = curve
	privateKey.D = new(big.Int).SetBytes(privateKeyBytes)
	privateKey.PublicKey.Curve = curve
	privateKey.PublicKey.X, privateKey.PublicKey.Y = curve.ScalarBaseMult(privateKeyBytes)

	publicKey := &privateKey.PublicKey
	address := generateAddress(publicKey)

	return &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    address,
	}, nil
}
