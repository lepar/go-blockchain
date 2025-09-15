package execution

import (
	"blockchain-client/src/models"
	"encoding/json"
	"fmt"
	"sync"
)

// State represents the global blockchain state
type State struct {
	Accounts map[string]*models.Account `json:"accounts"`
	Storage  map[string]models.Storage  `json:"storage"` // contract address -> storage mapping
	mu       sync.RWMutex
}

// NewState creates a new blockchain state
func NewState() *State {
	return &State{
		Accounts: make(map[string]*models.Account),
		Storage:  make(map[string]models.Storage),
	}
}

// GetAccount retrieves an account by address
func (s *State) GetAccount(address string) *models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if account, exists := s.Accounts[address]; exists {
		return account
	}

	// Create new account if it doesn't exist
	account := &models.Account{
		Address:    address,
		Balance:    0,
		Nonce:      0,
		IsContract: false,
		Storage:    make(map[string]string),
	}
	s.Accounts[address] = account
	return account
}

// SetAccount updates or creates an account
func (s *State) SetAccount(account *models.Account) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Accounts[account.Address] = account
}

// GetBalance returns the balance of an account
func (s *State) GetBalance(address string) int64 {
	account := s.GetAccount(address)
	return account.Balance
}

// SetBalance sets the balance of an account
func (s *State) SetBalance(address string, balance int64) {
	account := s.GetAccount(address)
	account.Balance = balance
	s.SetAccount(account)
}

// GetNonce returns the nonce of an account
func (s *State) GetNonce(address string) uint64 {
	account := s.GetAccount(address)
	return account.Nonce
}

// IncrementNonce increments the nonce of an account
func (s *State) IncrementNonce(address string) {
	account := s.GetAccount(address)
	account.Nonce++
	s.SetAccount(account)
}

// GetStorage returns a storage value for a contract
func (s *State) GetStorage(contractAddress, key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if storage, exists := s.Storage[contractAddress]; exists {
		return storage[key]
	}
	return ""
}

// SetStorage sets a storage value for a contract
func (s *State) SetStorage(contractAddress, key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Storage[contractAddress] == nil {
		s.Storage[contractAddress] = make(models.Storage)
	}
	s.Storage[contractAddress][key] = value
}

// DeployContract deploys a new contract
func (s *State) DeployContract(address string, code []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create account directly without calling GetAccount to avoid deadlock
	account := &models.Account{
		Address:    address,
		Balance:    0,
		Nonce:      0,
		IsContract: true,
		Code:       code,
		CodeHash:   fmt.Sprintf("%x", code), // Simple hash for now
		Storage:    make(map[string]string),
	}

	s.Accounts[address] = account
	return nil
}

// IsContract checks if an address is a contract
func (s *State) IsContract(address string) bool {
	account := s.GetAccount(address)
	return account.IsContract
}

// GetContractCode returns the bytecode of a contract
func (s *State) GetContractCode(address string) []byte {
	account := s.GetAccount(address)
	return account.Code
}

// Snapshot creates a snapshot of the current state
func (s *State) Snapshot() *State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := NewState()

	// Deep copy accounts
	for addr, account := range s.Accounts {
		accountCopy := *account
		accountCopy.Storage = make(map[string]string)
		for k, v := range account.Storage {
			accountCopy.Storage[k] = v
		}
		snapshot.Accounts[addr] = &accountCopy
	}

	// Deep copy storage
	for addr, storage := range s.Storage {
		storageCopy := make(models.Storage)
		for k, v := range storage {
			storageCopy[k] = v
		}
		snapshot.Storage[addr] = storageCopy
	}

	return snapshot
}

// RevertToSnapshot reverts the state to a previous snapshot
func (s *State) RevertToSnapshot(snapshot *State) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Accounts = snapshot.Accounts
	s.Storage = snapshot.Storage
}

// ToJSON converts the state to JSON for debugging
func (s *State) ToJSON() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
