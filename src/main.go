package main

import (
	"blockchain-client/src/api"
	"blockchain-client/src/block"
	"blockchain-client/src/execution"
	"blockchain-client/src/models"
	"fmt"
	"sync"
	"time"
)

type Blockchain struct {
	Blocks []models.Block
	mu     sync.RWMutex
}

// GetBlock returns a block by number
func (bc *Blockchain) GetBlock(blockNumber int) *models.Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if blockNumber < 0 || blockNumber >= len(bc.Blocks) {
		return nil
	}

	return &bc.Blocks[blockNumber]
}

// GetLatestBlock returns the latest block
func (bc *Blockchain) GetLatestBlock() *models.Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if len(bc.Blocks) == 0 {
		return nil
	}

	return &bc.Blocks[len(bc.Blocks)-1]
}

type BlockMiner struct {
	blockchain      *Blockchain
	executionEngine *execution.ExecutionEngine
	currentBlock    *models.Block
	pendingTxs      []models.Transaction
	txMutex         sync.Mutex
	stopChan        chan bool
	isRunning       bool
	mineChan        chan bool // Channel to trigger immediate mining
}

func main() {
	// 1. Initialize blockchain
	blockchain := &Blockchain{
		Blocks: make([]models.Block, 0),
	}

	// 2. Create genesis block
	fmt.Println("Creating Genesis Block...")

	genesisBlock := models.Block{
		Header: models.Header{
			BlockNumber: 0,
			PrevHash:    "0000000000000000000000000000000000000000000000000000000000000000",
			Hash:        block.HashBlock(&models.Block{}),
			Timestamp:   time.Now().Format(time.RFC3339),
		},
		Body: models.Body{
			Transactions: []models.Transaction{},
		},
	}

	blockchain.Blocks = append(blockchain.Blocks, genesisBlock)
	fmt.Printf("   Genesis block created with hash: %s\n", genesisBlock.Header.Hash)

	// 3. Initialize execution engine
	fmt.Println("Initializing Execution Engine...")
	executionEngine := execution.NewExecutionEngine()
	executionEngine.Start()

	// 4. Initialize block miner with execution engine
	miner := &BlockMiner{
		blockchain:      blockchain,
		executionEngine: executionEngine,
		currentBlock:    &genesisBlock,
		pendingTxs:      make([]models.Transaction, 0),
		stopChan:        make(chan bool),
		mineChan:        make(chan bool, 100), // Buffer for mining triggers
	}

	// 5. Initialize API server with miner
	fmt.Println("Starting API Server...")
	apiServer := api.NewAPI(executionEngine, "3000", miner)
	apiServer.SetBlockchain(blockchain)
	go func() {
		if err := apiServer.Start(); err != nil {
			fmt.Printf("   [API] Server error: %v\n", err)
		}
	}()

	// 6. Start the block mining goroutine
	miner.Start()

	select {}
}

// Start begins the block mining process
func (bm *BlockMiner) Start() {
	if bm.isRunning {
		return
	}

	bm.isRunning = true

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				bm.mineBlock()
			case <-bm.mineChan:
				bm.mineBlock()
			case <-bm.stopChan:
				return
			}
		}
	}()
}

// mineBlock creates a new block with pending transactions
func (bm *BlockMiner) mineBlock() {
	bm.txMutex.Lock()

	// Get pending transactions (only take 1 transaction)
	var pendingTxs []models.Transaction
	if len(bm.pendingTxs) > 0 {
		pendingTxs = []models.Transaction{bm.pendingTxs[0]}
		// Remove the first transaction from pending
		bm.pendingTxs = bm.pendingTxs[1:]
	}

	bm.txMutex.Unlock()

	// If no transactions, don't mine a block
	if len(pendingTxs) == 0 {
		return
	}

	// Execute transactions through the execution engine
	fmt.Println("Executing transactions...")

	// Convert transactions to pointers for the execution engine
	txPointers := make([]*models.Transaction, len(pendingTxs))
	for i := range pendingTxs {
		txPointers[i] = &pendingTxs[i]
	}

	// Add transactions to execution engine
	for _, tx := range txPointers {
		if err := bm.executionEngine.AddTransaction(tx); err != nil {
			fmt.Printf("   [MINER] Failed to add transaction: %v\n", err)
			continue
		}
	}

	// Execute block
	executionResult, err := bm.executionEngine.ExecuteBlock()
	if err != nil {
		fmt.Printf("   [MINER] Block execution failed: %v\n", err)
		return
	}

	if !executionResult.Success {
		fmt.Printf("   [MINER] Block execution failed: %s\n", executionResult.FailureReason)
		return
	}

	fmt.Printf("   [MINER] Block execution successful: %d transactions\n",
		len(executionResult.Transactions))

	// Create new block with executed transactions
	newBlock := block.GenerateBlock(*bm.currentBlock, pendingTxs)

	// Add block to blockchain
	bm.blockchain.mu.Lock()
	bm.blockchain.Blocks = append(bm.blockchain.Blocks, newBlock)
	bm.currentBlock = &newBlock
	bm.blockchain.mu.Unlock()

	fmt.Printf("   [MINER] Block #%d mined with %d transactions. Hash: %s\n",
		newBlock.Header.BlockNumber,
		len(pendingTxs),
		newBlock.Header.Hash[:16]+"...")
}

// TriggerMining triggers the mining of a new block
func (bm *BlockMiner) TriggerMining() {
	if bm.isRunning {
		select {
		case bm.mineChan <- true:
		default:
		}
	}
}

// AddTransaction adds a transaction to the miner's pending queue
func (bm *BlockMiner) AddTransaction(tx models.Transaction) {
	bm.txMutex.Lock()
	defer bm.txMutex.Unlock()

	bm.pendingTxs = append(bm.pendingTxs, tx)
}
