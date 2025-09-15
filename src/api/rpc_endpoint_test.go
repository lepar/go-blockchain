package api

import (
	"blockchain-client/src/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// MockExecutionEngine implements ExecutionEngineInterface for testing
type MockExecutionEngine struct{}

func (m *MockExecutionEngine) GetLatestBlockInfo() map[string]interface{} {
	return map[string]interface{}{
		"number":       12345,
		"hash":         "0x1234567890abcdef",
		"parentHash":   "0xabcdef1234567890",
		"timestamp":    1640995200,
		"transactions": []string{},
	}
}

func (m *MockExecutionEngine) GetBlockInfo(blockNumber int) (map[string]interface{}, error) {
	return map[string]interface{}{
		"number":       blockNumber,
		"hash":         "0x1234567890abcdef",
		"parentHash":   "0xabcdef1234567890",
		"timestamp":    1640995200,
		"transactions": []string{},
	}, nil
}

func (m *MockExecutionEngine) GetAccountForAPI(address string) interface{} {
	return map[string]interface{}{
		"address": address,
		"balance": 1000000000000000000, // 1 ETH in wei
		"nonce":   5,
		"code":    []byte{},
	}
}

func (m *MockExecutionEngine) GetBalance(address string) int64 {
	return 1000000000000000000 // 1 ETH in wei
}

func (m *MockExecutionEngine) GetStateForAPI() interface{} {
	return map[string]interface{}{
		"totalAccounts": 100,
	}
}

func (m *MockExecutionEngine) AddTransaction(tx *models.Transaction) error {
	// Mock implementation - always succeeds
	return nil
}

func (m *MockExecutionEngine) GetStorage(contractAddress, key string) string {
	// Mock implementation - return empty string for testing
	return ""
}

func TestJSONRPCBlockNumber(t *testing.T) {
	engine := &MockExecutionEngine{}
	api := NewAPI(engine, "3000", nil)

	// Create a JSON-RPC request for eth_blockNumber
	request := jsonrpcMessage{
		Version: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "eth_blockNumber",
		Params:  json.RawMessage(`[]`),
	}

	requestBody, _ := json.Marshal(request)

	// Create HTTP request
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call the handler
	api.handleJSONRPC(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response jsonrpcMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Version != "2.0" {
		t.Errorf("Expected version 2.0, got %s", response.Version)
	}

	if response.Error != nil {
		t.Errorf("Expected no error, got %v", response.Error)
	}

	// Check that result is a hex string
	var result string
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if result != "0x3039" { // 12345 in hex
		t.Errorf("Expected result 0x3039, got %s", result)
	}
}

func TestJSONRPCGetBalance(t *testing.T) {
	engine := &MockExecutionEngine{}
	api := NewAPI(engine, "3000", nil)

	// Create a JSON-RPC request for eth_getBalance
	request := jsonrpcMessage{
		Version: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "chain_getBlockByNumber",
		Params:  json.RawMessage(`["0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"]`),
	}

	requestBody, _ := json.Marshal(request)

	// Create HTTP request
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call the handler
	api.handleJSONRPC(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response jsonrpcMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Error != nil {
		t.Errorf("Expected no error, got %v", response.Error)
	}

	// Check that result is a hex string
	var result string
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	expectedBalance := "0xde0b6b3a7640000" // 1000000000000000000 in hex
	if result != expectedBalance {
		t.Errorf("Expected result %s, got %s", expectedBalance, result)
	}
}

func TestJSONRPCGetBlockByNumber(t *testing.T) {
	engine := &MockExecutionEngine{}
	api := NewAPI(engine, "3000", nil)

	// Create a JSON-RPC request for eth_getBlockByNumber
	request := jsonrpcMessage{
		Version: "2.0",
		ID:      json.RawMessage(`3`),
		Method:  "eth_getBlockByNumber",
		Params:  json.RawMessage(`["0x3039", false]`),
	}

	requestBody, _ := json.Marshal(request)

	// Create HTTP request
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call the handler
	api.handleJSONRPC(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response jsonrpcMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Error != nil {
		t.Errorf("Expected no error, got %v", response.Error)
	}

	// Check that result is a block object
	var result map[string]interface{}
	if err := json.Unmarshal(response.Result, &result); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if result["number"] != "0x3039" { // 12345 in hex
		t.Errorf("Expected block number 0x3039, got %v", result["number"])
	}
}

func TestJSONRPCInvalidMethod(t *testing.T) {
	engine := &MockExecutionEngine{}
	api := NewAPI(engine, "3000", nil)

	// Create a JSON-RPC request for an invalid method
	request := jsonrpcMessage{
		Version: "2.0",
		ID:      json.RawMessage(`4`),
		Method:  "eth_invalidMethod",
		Params:  json.RawMessage(`[]`),
	}

	requestBody, _ := json.Marshal(request)

	// Create HTTP request
	req, _ := http.NewRequest("POST", "/", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call the handler
	api.handleJSONRPC(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response jsonrpcMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Error == nil {
		t.Error("Expected error for invalid method")
	}

	if response.Error.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", response.Error.Code)
	}
}
