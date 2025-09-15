package models

// Models package for execution related data

// Account represents a blockchain account (EOA or contract)
type Account struct {
	Address     string            `json:"address"`
	Balance     int64             `json:"balance"`
	Nonce       uint64            `json:"nonce"`
	Code        []byte            `json:"code,omitempty"`        // Contract bytecode
	CodeHash    string            `json:"codeHash,omitempty"`    // Hash of contract code
	StorageRoot string            `json:"storageRoot,omitempty"` // Root of storage trie
	IsContract  bool              `json:"isContract"`
	Storage     map[string]string `json:"storage,omitempty"` // Contract storage (key-value pairs)
}

// Storage represents contract storage as key-value pairs
type Storage map[string]string

// CallFrame represents a function call context
type CallFrame struct {
	Caller  string            `json:"caller"`
	Callee  string            `json:"callee"`
	Value   int64             `json:"value"`
	Data    []byte            `json:"data"`
	Storage map[string]string `json:"storage"`
	Return  []byte            `json:"return"`
	Success bool              `json:"success"`
}

// ExecutionResult represents the result of a contract execution
type ExecutionResult struct {
	ReturnData []byte `json:"returnData"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}
