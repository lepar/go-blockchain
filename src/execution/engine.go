package execution

import (
	"blockchain-client/src/models"

	"fmt"
	"sync"
	"time"
)

// ExecutionEngine is the main component that handles transaction execution and state transitions
type ExecutionEngine struct {
	// Initialize the state
	state *State
	// Initialize the virutal machine
	vm          *VM
	txPool      []*models.Transaction
	txPoolMutex sync.RWMutex

	blockNumber uint64
	isRunning   bool
	stopChan    chan bool
}

// NewExecutionEngine creates a new execution engine instance
func NewExecutionEngine() *ExecutionEngine {
	state := NewState()
	vm := NewVM(state)

	// Initialize some test accounts with balances
	state.SetBalance("0xAlice", 1000000)    // 1M tokens for Alice
	state.SetBalance("0xBob", 1000000)      // 1M tokens for Bob

	return &ExecutionEngine{
		state:  state,
		vm:     vm,
		txPool: make([]*models.Transaction, 0),

		blockNumber: 0,
		stopChan:    make(chan bool),
	}
}

// Start - begins the execution engine
func (ee *ExecutionEngine) Start() {
	if ee.isRunning {
		return
	}

	ee.isRunning = true
	fmt.Println("   [EXECUTION] Engine started")
}

// Stop - stops the execution engine
func (ee *ExecutionEngine) Stop() {
	if !ee.isRunning {
		return
	}

	ee.isRunning = false
	ee.stopChan <- true
	fmt.Println("   [EXECUTION] Engine stopped")
}

// AddTransaction adds a transaction to the pool
func (ee *ExecutionEngine) AddTransaction(tx *models.Transaction) error {
	ee.txPoolMutex.Lock()
	defer ee.txPoolMutex.Unlock()

	// Validate transaction
	if err := ee.validateTransaction(tx); err != nil {
		return fmt.Errorf("transaction validation failed: %v", err)
	}

	ee.txPool = append(ee.txPool, tx)
	fmt.Printf("   [EXECUTION] Transaction added to pool: %s\n", tx.Hash)
	return nil
}

// GetPendingTransactions returns all pending transactions
func (ee *ExecutionEngine) GetPendingTransactions() []*models.Transaction {
	ee.txPoolMutex.RLock()
	defer ee.txPoolMutex.RUnlock()

	pending := make([]*models.Transaction, len(ee.txPool))
	copy(pending, ee.txPool)
	return pending
}

// ExecuteBlock executes all pending transactions and creates a new block
func (ee *ExecutionEngine) ExecuteBlock() (*BlockExecutionResult, error) {
	ee.txPoolMutex.Lock()

	// Get pending transactions
	pendingTxs := make([]*models.Transaction, len(ee.txPool))
	copy(pendingTxs, ee.txPool)

	// Clear transaction pool
	ee.txPool = ee.txPool[:0]

	ee.txPoolMutex.Unlock()

	// Create state snapshot for rollback if needed
	stateSnapshot := ee.state.Snapshot()

	// Execute transactions
	results := make([]*TransactionResult, 0)

	for i, tx := range pendingTxs {
		fmt.Printf("   [EXECUTION] Processing transaction %d/%d: %s\n", i+1, len(pendingTxs), tx.Hash)

		// Execute transaction
		result := ee.vm.Execute(tx)

		txResult := &TransactionResult{
			Transaction: tx,
			Success:     result.Success,

			ReturnData: result.ReturnData,
			Error:      result.Error,
		}

		results = append(results, txResult)

		if !result.Success {
			fmt.Printf("   [EXECUTION] Transaction failed: %s\n", result.Error)
			// Rollback state changes
			ee.state.RevertToSnapshot(stateSnapshot)
			return &BlockExecutionResult{
				BlockNumber:  ee.blockNumber,
				Transactions: results,

				Success:       false,
				FailureReason: result.Error,
			}, nil
		}
	}

	ee.blockNumber++

	return &BlockExecutionResult{
		BlockNumber:  ee.blockNumber - 1,
		Transactions: results,

		Success:   true,
		Timestamp: time.Now(),
	}, nil
}

// validateTransaction validates a transaction before adding to pool
func (ee *ExecutionEngine) validateTransaction(tx *models.Transaction) error {
	// Check if sender has sufficient balance
	if tx.Value > 0 {
		balance := ee.state.GetBalance(tx.From)
		if balance < tx.Value {
			return fmt.Errorf("insufficient balance: have %d, need %d", balance, tx.Value)
		}
	}

	// Check nonce (simplified - in real implementation you'd check against expected nonce)
	// For now, we'll just ensure the account exists

	// Check if transaction is not a duplicate
	for _, existingTx := range ee.txPool {
		if existingTx.Hash == tx.Hash {
			return fmt.Errorf("duplicate transaction")
		}
	}

	return nil
}

// GetState returns the current state
func (ee *ExecutionEngine) GetState() *State {
	return ee.state
}

// GetStateForAPI returns the current state as interface{} for API compatibility
func (ee *ExecutionEngine) GetStateForAPI() interface{} {
	accounts := make(map[string]interface{})
	for addr, account := range ee.state.Accounts {
		accounts[addr] = map[string]interface{}{
			"balance":    account.Balance,
			"nonce":      account.Nonce,
			"isContract": account.IsContract,
		}
	}

	return map[string]interface{}{
		"totalAccounts": len(ee.state.Accounts),
		"accounts":      accounts,
		"timestamp":     time.Now().Format(time.RFC3339),
	}
}

// GetAccount returns an account by address
func (ee *ExecutionEngine) GetAccount(address string) *models.Account {
	return ee.state.GetAccount(address)
}

// GetAccountForAPI returns an account as interface{} for API compatibility
func (ee *ExecutionEngine) GetAccountForAPI(address string) interface{} {
	account := ee.state.GetAccount(address)
	if account == nil {
		return nil
	}
	return map[string]interface{}{
		"address": account.Address,
		"balance": account.Balance,
		"nonce":   account.Nonce,
		"code":    account.Code,
	}
}

// GetBalance returns the balance of an account
func (ee *ExecutionEngine) GetBalance(address string) int64 {
	return ee.state.GetBalance(address)
}

// SetBalance sets the balance of an account (for testing/initialization)
func (ee *ExecutionEngine) SetBalance(address string, balance int64) {
	ee.state.SetBalance(address, balance)
}

// GetStorage returns a storage value for a contract
func (ee *ExecutionEngine) GetStorage(contractAddress, key string) string {
	return ee.state.GetStorage(contractAddress, key)
}

// DeployContract deploys a new contract
func (ee *ExecutionEngine) DeployContract(address string, code []byte) error {
	return ee.state.DeployContract(address, code)
}

// GetLatestBlockInfo returns information about the latest block
func (ee *ExecutionEngine) GetLatestBlockInfo() map[string]interface{} {
	return map[string]interface{}{
		"blockNumber":  ee.blockNumber,
		"hash":         fmt.Sprintf("0x%064d", ee.blockNumber),
		"timestamp":    time.Now().Format(time.RFC3339),
		"transactions": []interface{}{},
	}
}

// GetBlockInfo returns information about a specific block by number
func (ee *ExecutionEngine) GetBlockInfo(blockNumber int) (map[string]interface{}, error) {
	if blockNumber < 0 || uint64(blockNumber) > ee.blockNumber {
		return nil, fmt.Errorf("block not found")
	}

	return map[string]interface{}{
		"blockNumber":  blockNumber,
		"hash":         fmt.Sprintf("0x%064d", blockNumber),
		"timestamp":    time.Now().Format(time.RFC3339),
		"transactions": []interface{}{},
	}, nil
}

// BlockExecutionResult represents the result of executing a block
type BlockExecutionResult struct {
	BlockNumber  uint64               `json:"blockNumber"`
	Transactions []*TransactionResult `json:"transactions"`

	Success       bool      `json:"success"`
	FailureReason string    `json:"failureReason,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}

// TransactionResult represents the result of executing a single transaction
type TransactionResult struct {
	Transaction *models.Transaction `json:"transaction"`
	Success     bool                `json:"success"`

	ReturnData []byte `json:"returnData"`
	Error      string `json:"error,omitempty"`
}
