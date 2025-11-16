# Usage Examples

## Quick Start Guide

### 1. Start the Node

```bash
go run cmd/node/main.go
```

The node will start on:
- API: `http://localhost:3000`
- P2P: `ws://localhost:3001/ws`

### 2. Create Your First Wallet

```bash
curl http://localhost:3000/wallet/new
```

**Response:**
```json
{
  "address": "a1b2c3d4e5f6...",
  "publicKey": "04...",
  "privateKey": "abc123...",
  "warning": "Keep your private key secure!"
}
```

**⚠️ IMPORTANT:** Save the private key securely! You'll need it to send transactions.

### 3. Update Config with Miner Address

Edit `config.yaml` and set your wallet address:
```yaml
minerAddress: "a1b2c3d4e5f6..."  # Your wallet address from step 2
```

Restart the node.

### 4. Mine Your First Block

```bash
curl -X POST http://localhost:3000/mine
```

This will:
- Create a coinbase transaction with the mining reward (50 coins)
- Mine the block (this may take a few seconds depending on difficulty)
- Add the block to the chain

### 5. Check Your Balance

```bash
curl http://localhost:3000/wallet/balance/a1b2c3d4e5f6...
```

**Response:**
```json
{
  "address": "a1b2c3d4e5f6...",
  "balance": 50
}
```

### 6. Create a Second Wallet (Recipient)

```bash
curl http://localhost:3000/wallet/new
```

Save the address and private key.

### 7. Send a Transaction

```bash
curl -X POST http://localhost:3000/transaction \
  -H "Content-Type: application/json" \
  -d '{
    "from": "a1b2c3d4e5f6...",
    "to": "f6e5d4c3b2a1...",
    "amount": 10,
    "fee": 1,
    "key": "your_private_key_here"
  }'
```

### 8. Check Mempool

```bash
curl http://localhost:3000/mempool
```

You should see your transaction in the pending pool.

### 9. Mine Block with Transaction

```bash
curl -X POST http://localhost:3000/mine
```

### 10. Verify Transaction

```bash
# Check sender balance (should be 50 - 10 - 1 = 39)
curl http://localhost:3000/wallet/balance/a1b2c3d4e5f6...

# Check recipient balance (should be 10)
curl http://localhost:3000/wallet/balance/f6e5d4c3b2a1...
```

## Running Multiple Nodes

### Node 1 (Default)

```bash
# Uses config.yaml (ports 3000, 3001)
go run cmd/node/main.go
```

### Node 2

Create `config2.yaml`:
```yaml
consensus: pow
initialDifficulty: 2
miningReward: 50
nodeAddress: localhost
p2pPort: 3002
apiPort: 3001
minerAddress: "your_wallet_address"
targetBlockTime: 10m
```

Modify `cmd/node/main.go` temporarily to use `config2.yaml`, or use environment variables.

### Connect Nodes

From Node 1, connect to Node 2:
```bash
curl -X POST http://localhost:3000/peers/connect \
  -H "Content-Type: application/json" \
  -d '{"address": "localhost:3002"}'
```

### Verify Connection

```bash
curl http://localhost:3000/peers
```

## Advanced Examples

### Get Full Chain

```bash
curl http://localhost:3000/chain | jq '.length'
```

### Get Specific Block

```bash
curl http://localhost:3000/blocks/0  # Genesis block
curl http://localhost:3000/blocks/1  # First mined block
```

### Get Node Configuration

```bash
curl http://localhost:3000/config
```

## Troubleshooting

### Transaction Fails: "no UTXOs found"

**Solution:** Mine a block first to get coins:
```bash
curl -X POST http://localhost:3000/mine
```

### Transaction Fails: "insufficient balance"

**Solution:** Check your balance and ensure you have enough:
```bash
curl http://localhost:3000/wallet/balance/YOUR_ADDRESS
```

### Can't Connect to Peer

**Solution:** Ensure:
1. Both nodes are running
2. Correct port numbers
3. Firewall allows connections
4. Use `localhost` or correct IP address

### Mining Takes Too Long

**Solution:** Reduce difficulty in `config.yaml`:
```yaml
initialDifficulty: 1  # Lower = faster mining (less secure)
```

## Script Examples

### Bash Script: Create Wallet and Mine

```bash
#!/bin/bash

# Create wallet
WALLET=$(curl -s http://localhost:3000/wallet/new)
ADDRESS=$(echo $WALLET | jq -r '.address')
PRIVATE_KEY=$(echo $WALLET | jq -r '.privateKey')

echo "Wallet created: $ADDRESS"
echo "Private key: $PRIVATE_KEY"

# Mine block
curl -X POST http://localhost:3000/mine

# Check balance
curl -s http://localhost:3000/wallet/balance/$ADDRESS | jq
```

### Go Client Example: Send Transaction

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const API_URL = "http://localhost:3000"

type TransactionRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
	Fee    int64  `json:"fee"`
	Key    string `json:"key"`
}

func sendTransaction(fromAddr, toAddr string, amount, fee int64, privateKey string) (map[string]interface{}, error) {
	reqBody := TransactionRequest{
		From:   fromAddr,
		To:     toAddr,
		Amount: amount,
		Fee:    fee,
		Key:    privateKey,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(API_URL+"/transaction", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func main() {
	result, err := sendTransaction(
		"sender_address",
		"recipient_address",
		10,
		1,
		"private_key_hex",
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Result: %+v\n", result)
}
```

