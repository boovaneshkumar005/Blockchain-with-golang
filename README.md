# Complete Golang Blockchain Node

A production-quality blockchain implementation in Go featuring Proof of Work (PoW) and Proof of Stake (PoS) consensus mechanisms, UTXO model, digital wallets, P2P networking, and REST API.

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Blockchain Node                        │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   REST API   │  │  P2P Network │  │   Consensus  │      │
│  │   (Fiber)    │  │ (WebSockets) │  │  (PoW/PoS)   │      │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘      │
│         │                 │                 │                │
│  ┌──────▼─────────────────▼─────────────────▼───────┐      │
│  │              Blockchain Core                      │      │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐       │      │
│  │  │  Blocks  │  │   Chain  │  │   UTXO   │       │      │
│  │  │  Merkle  │  │ Validation│  │   Set    │       │      │
│  │  └──────────┘  └──────────┘  └──────────┘       │      │
│  └───────────────────────────────────────────────────┘      │
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  Mempool     │  │   Wallet     │  │ Transaction  │      │
│  │  (Pending)   │  │  (ECDSA)     │  │  (UTXO)      │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

## 📁 Project Structure

```
blockchain/
├── cmd/
│   └── node/
│       └── main.go              # Main entry point
├── internal/
│   ├── api/                     # REST API (Fiber)
│   │   └── api.go
│   ├── block/                   # Block structure & Merkle tree
│   │   └── block.go
│   ├── chain/                   # Blockchain logic & UTXO
│   │   └── chain.go
│   ├── consensus/               # PoW, PoS, difficulty
│   │   └── consensus.go
│   ├── config/                  # Configuration loader
│   │   └── config.go
│   ├── mempool/                 # Transaction pool
│   │   └── mempool.go
│   ├── network/                 # P2P networking
│   │   ├── message.go
│   │   ├── network.go
│   │   └── peer.go
│   ├── transaction/             # Transaction & UTXO model
│   │   └── transaction.go
│   └── wallet/                  # ECDSA wallet
│       └── wallet.go
├── config.yaml                  # Node configuration
├── go.mod                       # Go module
└── README.md                    # This file
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- Git

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd blockchain
```

2. Install dependencies:
```bash
go mod download
```

3. Configure the node (edit `config.yaml`):
```yaml
consensus: pow              # "pow" or "pos"
initialDifficulty: 2
miningReward: 50
nodeAddress: localhost
p2pPort: 3001
apiPort: 3000
minerAddress: ""            # Will be set when creating wallet
targetBlockTime: 10m
```

4. Run the node:
```bash
go run cmd/node/main.go
```

The node will start:
- **API Server**: `http://localhost:3000`
- **P2P Server**: `ws://localhost:3001/ws`

## 📚 Core Concepts

### 1. Block Structure

Each block contains:
- **Index**: Block number in the chain
- **Timestamp**: Unix timestamp
- **Hash**: SHA256 hash of the block
- **LastHash**: Hash of the previous block
- **MerkleRoot**: Root of the Merkle tree of transactions
- **Nonce**: Proof of Work nonce
- **Difficulty**: Mining difficulty level
- **Transactions**: List of transactions in the block

### 2. Merkle Tree

The Merkle tree provides efficient transaction verification:
- Each transaction is hashed
- Pairs of hashes are combined and hashed
- Process continues until a single root hash remains
- Allows efficient proof that a transaction is in a block

### 3. Consensus Mechanisms

#### Proof of Work (PoW)
- Miners compete to find a hash with leading zeros
- Difficulty determines number of leading zeros required
- First miner to find valid hash wins block reward
- Difficulty adjusts based on block mining time

#### Proof of Stake (PoS)
- Validators are selected based on stake (coins held)
- Higher stake = higher probability of being selected
- No energy-intensive mining required
- Validators are weighted by their stake

### 4. UTXO Model

**Unspent Transaction Output (UTXO)** model:
- Each transaction consumes UTXOs (inputs) and creates new UTXOs (outputs)
- UTXOs are tracked in a global set
- Prevents double-spending by ensuring UTXOs are only spent once
- Similar to Bitcoin's transaction model

**Transaction Flow**:
1. User selects UTXOs to spend
2. Creates transaction with inputs (UTXO references) and outputs (new UTXOs)
3. Signs transaction with private key
4. Transaction is broadcast to network
5. Miners include transaction in block
6. UTXOs are marked as spent, new UTXOs are created

### 5. Digital Wallet

- **ECDSA P-256**: Elliptic curve cryptography for key generation
- **Address Generation**: Hash160 (SHA256 + RIPEMD160) of public key
- **Transaction Signing**: ECDSA signature of transaction hash
- **Key Management**: Private keys must be kept secure

## 🔌 API Endpoints

### Chain Endpoints

#### GET `/chain`
Get the full blockchain.

**Response**:
```json
{
  "chain": [...],
  "length": 5
}
```

#### GET `/blocks/last`
Get the last block in the chain.

#### GET `/blocks/:index`
Get a specific block by index.

### Mining

#### POST `/mine`
Mine a new block with transactions from mempool.

**Response**:
```json
{
  "message": "Block mined successfully",
  "block": {...}
}
```

### Transactions

#### POST `/transaction`
Create and broadcast a new transaction.

**Request**:
```json
{
  "from": "wallet_address",
  "to": "recipient_address",
  "amount": 100,
  "fee": 1,
  "key": "private_key_hex"
}
```

**Response**:
```json
{
  "message": "Transaction created successfully",
  "transaction": {...}
}
```

#### GET `/mempool`
Get all pending transactions in the mempool.

### Wallet

#### GET `/wallet/new`
Create a new wallet.

**Response**:
```json
{
  "address": "wallet_address",
  "publicKey": "public_key_hex",
  "privateKey": "private_key_hex",
  "warning": "Keep your private key secure!"
}
```

#### GET `/wallet/balance/:addr`
Get balance for an address.

**Response**:
```json
{
  "address": "wallet_address",
  "balance": 150
}
```

### Network

#### POST `/peers/connect`
Connect to a peer node.

**Request**:
```json
{
  "address": "localhost:3002"
}
```

#### GET `/peers`
List all connected peers.

### Configuration

#### GET `/config`
Get node configuration.

**Response**:
```json
{
  "consensus": "pow",
  "difficulty": 2,
  "miningReward": 50,
  "minerAddress": "...",
  "targetBlockTime": "10m0s"
}
```

## 🔗 P2P Networking

### Message Types

- **NEW_BLOCK**: Broadcast new mined block
- **NEW_TRANSACTION**: Broadcast new transaction
- **REQUEST_CHAIN**: Request full blockchain
- **SEND_CHAIN**: Send full blockchain
- **REQUEST_MEMPOOL**: Request mempool
- **SEND_MEMPOOL**: Send mempool

### Network Behavior

1. **Peer Discovery**: Connect to peers via `/peers/connect`
2. **Chain Sync**: On connection, request full chain from peer
3. **Block Propagation**: New blocks are broadcast to all peers
4. **Transaction Propagation**: New transactions are broadcast to all peers
5. **Fork Resolution**: Longest chain rule (highest cumulative difficulty for PoW)

### Running Multiple Nodes

1. **Node 1** (default config):
```bash
go run cmd/node/main.go
```

2. **Node 2** (create new config):
```yaml
# config2.yaml
consensus: pow
initialDifficulty: 2
miningReward: 50
nodeAddress: localhost
p2pPort: 3002
apiPort: 3001
minerAddress: ""
targetBlockTime: 10m
```

```bash
# Modify main.go to use config2.yaml or use environment variable
go run cmd/node/main.go
```

3. **Connect nodes**:
```bash
curl -X POST http://localhost:3000/peers/connect \
  -H "Content-Type: application/json" \
  -d '{"address": "localhost:3002"}'
```

## 💰 Mining

### Manual Mining

Mine a block with transactions from mempool:
```bash
curl -X POST http://localhost:3000/mine
```

### Mining Process

1. Collect transactions from mempool
2. Calculate total fees
3. Create coinbase transaction (miner reward + fees)
4. Build block with transactions
5. Perform Proof of Work (find hash with leading zeros)
6. Add block to chain
7. Update UTXO set
8. Broadcast block to peers
9. Remove mined transactions from mempool

### Block Reward

- **Base Reward**: Configurable (default: 50)
- **Transaction Fees**: Sum of all transaction fees in block
- **Total Reward**: Base reward + transaction fees

## 🔐 Security Features

1. **ECDSA Signatures**: All transactions are cryptographically signed
2. **Hash Verification**: Block hashes must meet difficulty requirement
3. **Chain Validation**: Full chain validation on sync
4. **UTXO Validation**: Prevents double-spending
5. **Signature Verification**: All transactions verified before acceptance

## 🧪 Testing Workflow

### 1. Create Wallets

```bash
# Wallet 1
curl http://localhost:3000/wallet/new

# Wallet 2
curl http://localhost:3000/wallet/new
```

### 2. Mine Initial Block (Get Coins)

```bash
# Set miner address in config, then:
curl -X POST http://localhost:3000/mine
```

### 3. Check Balance

```bash
curl http://localhost:3000/wallet/balance/<address>
```

### 4. Send Transaction

```bash
curl -X POST http://localhost:3000/transaction \
  -H "Content-Type: application/json" \
  -d '{
    "from": "<sender_address>",
    "to": "<recipient_address>",
    "amount": 10,
    "fee": 1,
    "key": "<sender_private_key>"
  }'
```

### 5. Mine Block with Transaction

```bash
curl -X POST http://localhost:3000/mine
```

### 6. Verify Transaction

```bash
# Check recipient balance
curl http://localhost:3000/wallet/balance/<recipient_address>

# Check chain
curl http://localhost:3000/chain
```

## 📊 Postman Collection

Import the following collection for easy API testing:

```json
{
  "info": {
    "name": "Blockchain Node API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Get Chain",
      "request": {
        "method": "GET",
        "url": "http://localhost:3000/chain"
      }
    },
    {
      "name": "Create Wallet",
      "request": {
        "method": "GET",
        "url": "http://localhost:3000/wallet/new"
      }
    },
    {
      "name": "Mine Block",
      "request": {
        "method": "POST",
        "url": "http://localhost:3000/mine"
      }
    },
    {
      "name": "Create Transaction",
      "request": {
        "method": "POST",
        "url": "http://localhost:3000/transaction",
        "header": [{"key": "Content-Type", "value": "application/json"}],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"from\": \"\",\n  \"to\": \"\",\n  \"amount\": 10,\n  \"fee\": 1,\n  \"key\": \"\"\n}"
        }
      }
    }
  ]
}
```

## 🔧 Configuration

### Consensus Types

- **pow**: Proof of Work (Hashcash-style)
- **pos**: Proof of Stake (validator-based)

### Difficulty Adjustment

- Automatically adjusts based on block mining time
- Target time: 10 minutes (configurable)
- If blocks mined too fast → increase difficulty
- If blocks mined too slow → decrease difficulty

### Switching Consensus

Edit `config.yaml`:
```yaml
consensus: pos  # Change from "pow" to "pos"
```

Restart the node.

## 🏛️ Architecture Decisions

1. **Clean Architecture**: Separation of concerns with internal packages
2. **Interface-Based Design**: Easy to swap implementations
3. **Concurrent Safety**: Mutexes for thread-safe operations
4. **WebSocket P2P**: Real-time peer communication
5. **REST API**: Standard HTTP interface for client interaction
6. **UTXO Model**: Bitcoin-like transaction model
7. **Merkle Trees**: Efficient transaction verification

## 🐛 Troubleshooting

### Port Already in Use

Change ports in `config.yaml`:
```yaml
p2pPort: 3002
apiPort: 3001
```

### Connection Refused

Ensure:
- Node is running
- Correct port numbers
- Firewall allows connections

### Invalid Transaction

Check:
- Sufficient balance
- Valid private key
- Correct address format
- UTXOs available

## 📝 License

This project is open source and available for educational purposes.

## 🤝 Contributing

Contributions are welcome! Please ensure:
- Code follows Go conventions
- Tests are included
- Documentation is updated

## 📖 Further Reading

- [Bitcoin Whitepaper](https://bitcoin.org/bitcoin.pdf)
- [Ethereum Whitepaper](https://ethereum.org/en/whitepaper/)
- [Merkle Trees](https://en.wikipedia.org/wiki/Merkle_tree)
- [Proof of Work](https://en.wikipedia.org/wiki/Proof_of_work)
- [Proof of Stake](https://en.wikipedia.org/wiki/Proof_of_stake)
- [UTXO Model](https://en.bitcoin.it/wiki/UTXO)

---

**Built with ❤️ using Go**

