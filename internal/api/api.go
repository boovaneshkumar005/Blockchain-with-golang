package api

import (
	"log"
	"strconv"

	"blockchain/internal/chain"
	"blockchain/internal/consensus"
	"blockchain/internal/mempool"
	"blockchain/internal/network"
	"blockchain/internal/transaction"
	"blockchain/internal/wallet"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// API handles REST API endpoints
type API struct {
	app        *fiber.App
	blockchain *chain.Blockchain
	mempool    *mempool.Mempool
	network    *network.Network
	consensus  *consensus.Consensus
}

// NewAPI creates a new API instance
func NewAPI(blockchain *chain.Blockchain, mempool *mempool.Mempool, network *network.Network, consensus *consensus.Consensus) *API {
	app := fiber.New(fiber.Config{
		AppName: "Blockchain Node",
	})

	api := &API{
		app:        app,
		blockchain: blockchain,
		mempool:    mempool,
		network:    network,
		consensus:  consensus,
	}

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Routes
	api.setupRoutes()

	return api
}

// setupRoutes sets up all API routes
func (a *API) setupRoutes() {
	// Chain endpoints
	a.app.Get("/chain", a.getChain)
	a.app.Get("/blocks/last", a.getLastBlock)
	a.app.Get("/blocks/:index", a.getBlock)

	// Mining endpoint
	a.app.Post("/mine", a.mineBlock)

	// Transaction endpoints
	a.app.Post("/transaction", a.createTransaction)
	a.app.Get("/mempool", a.getMempool)

	// Wallet endpoints
	a.app.Get("/wallet/new", a.createWallet)
	a.app.Get("/wallet/balance/:addr", a.getBalance)

	// Peer endpoints
	a.app.Post("/peers/connect", a.connectPeer)
	a.app.Get("/peers", a.getPeers)

	// Config endpoint
	a.app.Get("/config", a.getConfig)
}

// Start starts the API server
func (a *API) Start(port string) {
	log.Printf("API server starting on port %s", port)
	log.Fatal(a.app.Listen(":" + port))
}

// getChain returns the full blockchain
func (a *API) getChain(c *fiber.Ctx) error {
	blocks := a.blockchain.GetAllBlocks()
	return c.JSON(fiber.Map{
		"chain":  blocks,
		"length": len(blocks),
	})
}

// getLastBlock returns the last block
func (a *API) getLastBlock(c *fiber.Ctx) error {
	lastBlock := a.blockchain.LastBlock()
	if lastBlock == nil {
		return c.Status(404).JSON(fiber.Map{"error": "no blocks found"})
	}
	return c.JSON(lastBlock)
}

// getBlock returns a block by index
func (a *API) getBlock(c *fiber.Ctx) error {
	index, err := strconv.ParseInt(c.Params("index"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid index"})
	}

	block := a.blockchain.GetBlock(index)
	if block == nil {
		return c.Status(404).JSON(fiber.Map{"error": "block not found"})
	}

	return c.JSON(block)
}

// mineBlock mines a new block
func (a *API) mineBlock(c *fiber.Ctx) error {
	// Get transactions from mempool
	transactions := a.mempool.GetTransactions()

	// Calculate total fees
	var totalFees int64
	for _, tx := range transactions {
		totalFees += tx.Fee
	}

	// Create coinbase transaction
	coinbase := a.blockchain.CreateCoinbaseTransaction(a.consensus.MinerAddress, totalFees)
	coinbase.ID = coinbase.CalculateID()

	// Add coinbase to transactions
	allTransactions := append([]*transaction.Transaction{coinbase}, transactions...)

	// Mine block
	newBlock, err := a.blockchain.AddBlock(allTransactions)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Remove mined transactions from mempool
	for _, tx := range transactions {
		a.mempool.RemoveTransaction(tx.ID)
	}

	// Broadcast block
	a.network.BroadcastBlock(newBlock)

	return c.JSON(fiber.Map{
		"message": "Block mined successfully",
		"block":   newBlock,
	})
}

// createTransactionRequest represents a transaction creation request
type createTransactionRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
	Fee    int64  `json:"fee"`
	Key    string `json:"key"` // Private key for signing
}

// createTransaction creates a new transaction
func (a *API) createTransaction(c *fiber.Ctx) error {
	var req createTransactionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	// Get UTXOs for sender
	utxos := a.blockchain.GetUTXOsForAddress(req.From)
	if len(utxos) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "no UTXOs found for address"})
	}

	// Select UTXOs to spend (simplified - select all)
	var totalInput int64
	var inputs []*transaction.Input
	for _, utxo := range utxos {
		totalInput += utxo.Output.Amount
		inputs = append(inputs, &transaction.Input{
			TxID:      utxo.TxID,
			OutputIdx: utxo.OutputIdx,
		})
	}

	// Check balance
	if totalInput < req.Amount+req.Fee {
		return c.Status(400).JSON(fiber.Map{"error": "insufficient balance"})
	}

	// Create outputs
	outputs := []*transaction.Output{
		{
			Address: req.To,
			Amount:  req.Amount,
		},
	}

	// Add change output if needed
	change := totalInput - req.Amount - req.Fee
	if change > 0 {
		outputs = append(outputs, &transaction.Output{
			Address: req.From,
			Amount:  change,
		})
	}

	// Get wallet from private key
	wallet, err := wallet.WalletFromPrivateKey(req.Key)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid private key"})
	}

	// Verify address matches
	if wallet.Address != req.From {
		return c.Status(400).JSON(fiber.Map{"error": "address does not match private key"})
	}

	// Create transaction with public key
	tx := transaction.NewTransaction(req.From, wallet.GetPublicKeyString(), req.To, req.Amount, req.Fee, inputs, outputs)

	// Sign transaction
	if err := tx.Sign(wallet.PrivateKey); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "failed to sign transaction"})
	}

	// Validate transaction
	if err := a.blockchain.ValidateTransaction(tx); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Add to mempool
	if err := a.mempool.AddTransaction(tx); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Broadcast transaction
	a.network.BroadcastTransaction(tx)

	return c.JSON(fiber.Map{
		"message":     "Transaction created successfully",
		"transaction": tx,
	})
}

// getMempool returns all transactions in the mempool
func (a *API) getMempool(c *fiber.Ctx) error {
	transactions := a.mempool.GetTransactions()
	return c.JSON(fiber.Map{
		"transactions": transactions,
		"count":        len(transactions),
	})
}

// createWallet creates a new wallet
func (a *API) createWallet(c *fiber.Ctx) error {
	newWallet, err := wallet.NewWallet()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create wallet"})
	}

	return c.JSON(fiber.Map{
		"address":    newWallet.Address,
		"publicKey":  newWallet.GetPublicKeyString(),
		"privateKey": newWallet.GetPrivateKeyString(),
		"warning":    "Keep your private key secure!",
	})
}

// getBalance returns the balance for an address
func (a *API) getBalance(c *fiber.Ctx) error {
	address := c.Params("addr")
	balance := a.blockchain.GetBalance(address)
	return c.JSON(fiber.Map{
		"address": address,
		"balance": balance,
	})
}

// connectPeerRequest represents a peer connection request
type connectPeerRequest struct {
	Address string `json:"address"`
}

// connectPeer connects to a peer
func (a *API) connectPeer(c *fiber.Ctx) error {
	var req connectPeerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := a.network.ConnectToPeer(req.Address); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "Connected to peer",
		"address": req.Address,
	})
}

// getPeers returns all connected peers
func (a *API) getPeers(c *fiber.Ctx) error {
	peers := a.network.GetPeers()
	return c.JSON(fiber.Map{
		"peers": peers,
		"count": len(peers),
	})
}

// getConfig returns the node configuration
func (a *API) getConfig(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"consensus":        string(a.consensus.Type),
		"difficulty":      a.consensus.Difficulty,
		"miningReward":    a.consensus.MiningReward,
		"minerAddress":    a.consensus.MinerAddress,
		"targetBlockTime": a.consensus.TargetTime.String(),
	})
}

