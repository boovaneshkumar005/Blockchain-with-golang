package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blockchain/internal/api"
	"blockchain/internal/chain"
	"blockchain/internal/config"
	"blockchain/internal/consensus"
	"blockchain/internal/mempool"
	"blockchain/internal/network"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Parse target block time
	targetTime, err := cfg.GetTargetBlockTimeDuration()
	if err != nil {
		log.Fatalf("Invalid target block time: %v", err)
	}

	// Create consensus
	consensusType := consensus.ConsensusType(cfg.Consensus)
	if consensusType != consensus.ConsensusPoW && consensusType != consensus.ConsensusPoS {
		log.Fatalf("Invalid consensus type: %s (must be 'pow' or 'pos')", cfg.Consensus)
	}

	consensusInstance := consensus.NewConsensus(
		consensusType,
		cfg.InitialDifficulty,
		targetTime,
		cfg.MiningReward,
		cfg.MinerAddress,
	)

	// Create blockchain
	blockchain := chain.NewBlockchain(consensusInstance)

	// Create mempool
	mempoolInstance := mempool.NewMempool(1000)

	// Create network
	nodeID := cfg.NodeAddress + ":" + cfg.P2PPort
	networkInstance := network.NewNetwork(nodeID, cfg.NodeAddress+":"+cfg.P2PPort, blockchain, mempoolInstance)

	// Create API
	apiInstance := api.NewAPI(blockchain, mempoolInstance, networkInstance, consensusInstance)

	// Start P2P server in goroutine
	go func() {
		networkInstance.Start(cfg.P2PPort)
	}()

	// Start API server in goroutine
	go func() {
		apiInstance.Start(cfg.APIPort)
	}()

	// Cleanup old transactions periodically
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			mempoolInstance.CleanupOldTransactions(1 * time.Hour)
		}
	}()

	log.Println("Blockchain node started successfully!")
	log.Printf("API server: http://localhost:%s", cfg.APIPort)
	log.Printf("P2P server: ws://localhost:%s/ws", cfg.P2PPort)
	log.Printf("Consensus: %s", cfg.Consensus)
	log.Printf("Difficulty: %d", cfg.InitialDifficulty)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
}

