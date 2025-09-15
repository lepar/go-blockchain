package api

import (
	"blockchain-client/src/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// ExecutionEngineInterface defines the interface for execution engine operations
type ExecutionEngineInterface interface {
	GetLatestBlockInfo() map[string]interface{}
	GetBlockInfo(blockNumber int) (map[string]interface{}, error)
	GetAccountForAPI(address string) interface{}
	GetBalance(address string) int64
	GetStateForAPI() interface{}
	GetStorage(contractAddress, key string) string
	AddTransaction(tx *models.Transaction) error
}

// BlockchainInterface defines the interface for blockchain operations
type BlockchainInterface interface {
	GetBlock(blockNumber int) *models.Block
	GetLatestBlock() *models.Block
}

// JSON-RPC 2.0 message structure
type jsonrpcMessage struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Error   *jsonError      `json:"error,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

type jsonError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// API represents the JSON-RPC API server
type API struct {
	executionEngine ExecutionEngineInterface
	blockchain      BlockchainInterface
	port            string
	server          *http.Server
	miner           interface {
		TriggerMining()
		AddTransaction(tx models.Transaction)
	}
}

// NewAPI creates a new API server instance
func NewAPI(executionEngine ExecutionEngineInterface, port string, miner interface {
	TriggerMining()
	AddTransaction(tx models.Transaction)
}) *API {
	return &API{
		executionEngine: executionEngine,
		port:            port,
		miner:           miner,
	}
}

// SetBlockchain sets the blockchain interface for the API
func (api *API) SetBlockchain(blockchain BlockchainInterface) {
	api.blockchain = blockchain
}

// Start begins the HTTP server
func (api *API) Start() error {
	mux := http.NewServeMux()

	// Register JSON-RPC endpoint
	mux.HandleFunc("/", api.handleJSONRPC)

	api.server = &http.Server{
		Addr:         ":" + api.port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Printf("   [API] JSON-RPC Server starting on port %s\n", api.port)
	return api.server.ListenAndServe()
}

// handleJSONRPC handles JSON-RPC requests
func (api *API) handleJSONRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the JSON-RPC request
	var msg jsonrpcMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		api.sendError(w, nil, -32700, "Parse error", err.Error())
		return
	}

	// Validate JSON-RPC version
	if msg.Version != "2.0" {
		api.sendError(w, msg.ID, -32600, "Invalid Request", "JSON-RPC version must be 2.0")
		return
	}

	// Handle the request
	response := api.handleRequest(&msg)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleRequest routes JSON-RPC methods to their handlers
func (api *API) handleRequest(msg *jsonrpcMessage) *jsonrpcMessage {
	switch msg.Method {
	// Required chain methods
	case "chain_getLatestBlock":
		return api.handleChainGetLatestBlock(msg)
	case "chain_getBlockByNumber":
		return api.handleChainGetBlockByNumber(msg)
	case "chain_sendTx":
		return api.handleChainSendTx(msg)
	case "chain_call":
		return api.handleChainCall(msg)

	default:
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32601,
				Message: "Method not found",
				Data:    msg.Method,
			},
		}
	}
}

// Helper function to send error responses
func (api *API) sendError(w http.ResponseWriter, id json.RawMessage, code int, message, data string) {
	response := &jsonrpcMessage{
		Version: "2.0",
		ID:      id,
		Error: &jsonError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper function to send success responses
func (api *API) sendSuccess(msg *jsonrpcMessage, result interface{}) *jsonrpcMessage {
	resultBytes, err := json.Marshal(result)
	if err != nil {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32603,
				Message: "Internal error",
				Data:    err.Error(),
			},
		}
	}

	return &jsonrpcMessage{
		Version: "2.0",
		ID:      msg.ID,
		Result:  resultBytes,
	}
}

// chain_getLatestBlock - returns the full block
func (api *API) handleChainGetLatestBlock(msg *jsonrpcMessage) *jsonrpcMessage {
	if api.blockchain == nil {
		// Fallback to execution engine if blockchain not available
		latestBlock := api.executionEngine.GetLatestBlockInfo()
		return api.sendSuccess(msg, latestBlock)
	}

	latestBlock := api.blockchain.GetLatestBlock()
	if latestBlock == nil {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Result:  json.RawMessage("null"),
		}
	}

	// Convert transactions to API format
	transactions := make([]map[string]interface{}, len(latestBlock.Body.Transactions))
	for i, tx := range latestBlock.Body.Transactions {
		transactions[i] = map[string]interface{}{
			"from":  tx.From,
			"to":    tx.To,
			"value": tx.Value,
			"data":  tx.Data,
			"hash":  tx.Hash,
		}
	}

	blockInfo := map[string]interface{}{
		"number":       latestBlock.Header.BlockNumber,
		"hash":         latestBlock.Header.Hash,
		"prevHash":     latestBlock.Header.PrevHash,
		"timestamp":    latestBlock.Header.Timestamp,
		"transactions": transactions,
	}

	// Return the full block information
	return api.sendSuccess(msg, blockInfo)
}

// chain_getBlockByNumber - returns the full block with block number
func (api *API) handleChainGetBlockByNumber(msg *jsonrpcMessage) *jsonrpcMessage {
	var params []interface{}
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params) < 1 {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    "Expected [blockNumber]",
			},
		}
	}

	blockNumberStr := fmt.Sprintf("%v", params[0])
	var blockNumber int

	// Handle special block numbers
	switch blockNumberStr {
	case "latest":
		latestBlock := api.executionEngine.GetLatestBlockInfo()
		blockNumber = latestBlock["number"].(int)
	default:
		// Parse hex or decimal number
		if len(blockNumberStr) > 2 && blockNumberStr[:2] == "0x" {
			// Hex number
			if num, err := strconv.ParseInt(blockNumberStr[2:], 16, 64); err == nil {
				blockNumber = int(num)
			} else {
				return &jsonrpcMessage{
					Version: "2.0",
					ID:      msg.ID,
					Error: &jsonError{
						Code:    -32602,
						Message: "Invalid params",
						Data:    "Invalid hex block number",
					},
				}
			}
		} else {
			// Decimal number
			if num, err := strconv.Atoi(blockNumberStr); err == nil {
				blockNumber = num
			} else {
				return &jsonrpcMessage{
					Version: "2.0",
					ID:      msg.ID,
					Error: &jsonError{
						Code:    -32602,
						Message: "Invalid params",
						Data:    "Invalid block number",
					},
				}
			}
		}
	}

	if api.blockchain == nil {
		// Fallback to execution engine if blockchain not available
		blockInfo, err := api.executionEngine.GetBlockInfo(blockNumber)
		if err != nil {
			return &jsonrpcMessage{
				Version: "2.0",
				ID:      msg.ID,
				Result:  json.RawMessage("null"),
			}
		}
		return api.sendSuccess(msg, blockInfo)
	}

	// Get block from blockchain
	block := api.blockchain.GetBlock(blockNumber)
	if block == nil {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Result:  json.RawMessage("null"),
		}
	}

	// Convert transactions to API format
	transactions := make([]map[string]interface{}, len(block.Body.Transactions))
	for i, tx := range block.Body.Transactions {
		transactions[i] = map[string]interface{}{
			"from":  tx.From,
			"to":    tx.To,
			"value": tx.Value,
			"data":  tx.Data,
			"hash":  tx.Hash,
		}
	}

	blockInfo := map[string]interface{}{
		"number":       block.Header.BlockNumber,
		"hash":         block.Header.Hash,
		"prevHash":     block.Header.PrevHash,
		"timestamp":    block.Header.Timestamp,
		"transactions": transactions,
	}

	// Return the full block information
	return api.sendSuccess(msg, blockInfo)
}

// chain_sendTx - includes the tx on top of the chain and returns the latest state
func (api *API) handleChainSendTx(msg *jsonrpcMessage) *jsonrpcMessage {
	var params []interface{}
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params) < 1 {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    "Expected [transactionObject]",
			},
		}
	}

	// Parse transaction object
	txObj, ok := params[0].(map[string]interface{})
	if !ok {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    "Expected transaction object",
			},
		}
	}

	// Extract transaction fields
	from, _ := txObj["from"].(string)
	to, _ := txObj["to"].(string)
	data, _ := txObj["data"].(string)
	value := int64(0)
	if val, exists := txObj["value"]; exists {
		if valStr, ok := val.(string); ok {
			if len(valStr) > 2 && valStr[:2] == "0x" {
				if num, err := strconv.ParseInt(valStr[2:], 16, 64); err == nil {
					value = num
				}
			}
		}
	}

	// Generate transaction hash
	txHash := fmt.Sprintf("0x%064x", time.Now().UnixNano())

	// Create transaction object
	tx := &models.Transaction{
		From:  from,
		To:    to,
		Value: value,
		Data:  data,
		Hash:  txHash,
	}

	// Add transaction to miner's pending queue
	api.miner.AddTransaction(*tx)

	// Trigger mining to process the transaction immediately
	api.miner.TriggerMining()

	// Get the latest state after adding the transaction
	latestState := api.executionEngine.GetStateForAPI()

	// Return both transaction hash and latest state
	result := map[string]interface{}{
		"txHash": txHash,
		"state":  latestState,
	}

	return api.sendSuccess(msg, result)
}

// chain_call - takes a function name and arguments, simulates and returns the return value
func (api *API) handleChainCall(msg *jsonrpcMessage) *jsonrpcMessage {
	var params []interface{}
	if err := json.Unmarshal(msg.Params, &params); err != nil || len(params) < 2 {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    "Expected [functionName, arguments...]",
			},
		}
	}

	functionName, ok := params[0].(string)
	if !ok {
		return &jsonrpcMessage{
			Version: "2.0",
			ID:      msg.ID,
			Error: &jsonError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    "Expected function name as string",
			},
		}
	}

	// Extract arguments (skip the first parameter which is the function name)
	arguments := params[1:]

	// Simulate the function call
	// For now, return a mock result based on the function name
	var result interface{}

	switch functionName {
	case "getBalance":
		if len(arguments) > 0 {
			address := fmt.Sprintf("%v", arguments[0])
			balance := api.executionEngine.GetBalance(address)
			result = fmt.Sprintf("0x%x", balance)
		} else {
			result = "0x0"
		}
	case "getTokenBalance":
		if len(arguments) > 1 {
			tokenAddress := fmt.Sprintf("%v", arguments[0])
			userAddress := fmt.Sprintf("%v", arguments[1])
			// For now, return the native balance as token balance
			// In a real implementation, this would query the token contract storage
			balance := api.executionEngine.GetBalance(userAddress)
			// Log the token address for debugging
			fmt.Printf("Getting token balance for token %s, user %s: %d\n", tokenAddress, userAddress, balance)
			result = fmt.Sprintf("0x%x", balance)
		} else {
			result = "0x0"
		}
	case "getPoolInfo":
		if len(arguments) > 0 {
			poolAddress := fmt.Sprintf("%v", arguments[0])
			// Get pool information from storage
			// In a real implementation, this would query the exchange contract
			result = map[string]interface{}{
				"tokenA":      "0xTokenA",
				"tokenB":      "0xTokenB",
				"reserveA":    fmt.Sprintf("0x%x", api.executionEngine.GetBalance("0xTokenA")),
				"reserveB":    fmt.Sprintf("0x%x", api.executionEngine.GetBalance("0xTokenB")),
				"poolAddress": poolAddress,
			}
		} else {
			result = map[string]interface{}{}
		}
	case "getExchangeInfo":
		if len(arguments) > 0 {
			_ = fmt.Sprintf("%v", arguments[0]) // exchangeAddress (not used in this simplified implementation)
			// Get exchange information from storage
			// This would query the exchange contract storage
			result = map[string]interface{}{
				"exchangeAddress": fmt.Sprintf("%v", arguments[0]),
				"initialized":     true,
				"tokenA":          "0xTokenA",
				"tokenB":          "0xTokenB",
				"reserveA":        fmt.Sprintf("0x%x", api.executionEngine.GetBalance("0xTokenA")),
				"reserveB":        fmt.Sprintf("0x%x", api.executionEngine.GetBalance("0xTokenB")),
			}
		} else {
			result = map[string]interface{}{}
		}
	case "getPrice":
		if len(arguments) > 0 {
			exchangeAddress := fmt.Sprintf("%v", arguments[0])
			// Query the exchange contract storage for reserves
			reserveAStr := api.executionEngine.GetStorage(exchangeAddress, "reserveA")
			reserveBStr := api.executionEngine.GetStorage(exchangeAddress, "reserveB")

			// Convert string reserves to integers
			reserveA, _ := strconv.ParseInt(reserveAStr, 10, 64)
			reserveB, _ := strconv.ParseInt(reserveBStr, 10, 64)

			var price float64
			if reserveA > 0 {
				price = float64(reserveB) / float64(reserveA)
			} else {
				price = 0
			}

			result = fmt.Sprintf("%.6f", price)
		} else {
			result = "0.000000"
		}
	case "getReserves":
		if len(arguments) > 0 {
			exchangeAddress := fmt.Sprintf("%v", arguments[0])
			// Get reserves from exchange contract storage
			reserveA := api.executionEngine.GetStorage(exchangeAddress, "reserveA")
			reserveB := api.executionEngine.GetStorage(exchangeAddress, "reserveB")

			result = map[string]interface{}{
				"reserveA": reserveA,
				"reserveB": reserveB,
			}
		} else {
			result = map[string]interface{}{
				"reserveA": "0",
				"reserveB": "0",
			}
		}
	default:
		result = "0x0"
	}

	return api.sendSuccess(msg, result)
}
