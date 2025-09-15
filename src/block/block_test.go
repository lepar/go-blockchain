package block

import (
	"blockchain-client/src/models"
	"testing"
	"time"
)

// TestGenerateBlock tests the GenerateBlock function
func TestGenerateBlock(t *testing.T) {
	// Create a previous block
	prevBlock := models.Block{
		Header: models.Header{
			BlockNumber: 5,
			PrevHash:    "0x0000000000000000000000000000000000000000000000000000000000000005",
			Hash:        "0x0000000000000000000000000000000000000000000000000000000000000006",
			Timestamp:   "2024-01-01T00:00:00Z",
		},
		Body: models.Body{
			Transactions: []models.Transaction{},
		},
	}

	// Create some test transactions
	transactions := []models.Transaction{
		{
			From:  "0x1234567890123456789012345678901234567890",
			To:    "0x0987654321098765432109876543210987654321",
			Value: 1000,
			Data:  "transfer",
			Hash:  "0x1111111111111111111111111111111111111111111111111111111111111111",
		},
		{
			From:  "0x0987654321098765432109876543210987654321",
			To:    "0x1234567890123456789012345678901234567890",
			Value: 500,
			Data:  "transfer back",
			Hash:  "0x2222222222222222222222222222222222222222222222222222222222222222",
		},
	}

	// Generate new block
	newBlock := GenerateBlock(prevBlock, transactions)

	// Test block number increment
	if newBlock.Header.BlockNumber != 6 {
		t.Errorf("Expected block number 6, got %d", newBlock.Header.BlockNumber)
	}

	// Test previous hash
	if newBlock.Header.PrevHash != prevBlock.Header.Hash {
		t.Errorf("Expected previous hash %s, got %s", prevBlock.Header.Hash, newBlock.Header.PrevHash)
	}

	// Test timestamp format
	if _, err := time.Parse(time.RFC3339, newBlock.Header.Timestamp); err != nil {
		t.Errorf("Invalid timestamp format: %v", err)
	}

	// Test transactions
	if len(newBlock.Body.Transactions) != 2 {
		t.Errorf("Expected 2 transactions, got %d", len(newBlock.Body.Transactions))
	}

	// Test transaction content
	if newBlock.Body.Transactions[0].From != "0x1234567890123456789012345678901234567890" {
		t.Errorf("Expected first transaction from address to match")
	}

	if newBlock.Body.Transactions[1].Value != 500 {
		t.Errorf("Expected second transaction value 500, got %d", newBlock.Body.Transactions[1].Value)
	}

	// Test that hash is generated
	if newBlock.Header.Hash == "" {
		t.Errorf("Expected hash to be generated, got empty string")
	}

	// Test hash length (SHA256 = 64 hex characters)
	if len(newBlock.Header.Hash) != 64 {
		t.Errorf("Expected hash length 64, got %d", len(newBlock.Header.Hash))
	}
}

// TestHashBlock tests the HashBlock function
func TestHashBlock(t *testing.T) {
	block := &models.Block{
		Header: models.Header{
			BlockNumber: 42,
			PrevHash:    "0x0000000000000000000000000000000000000000000000000000000000000042",
			Timestamp:   "2024-01-01T12:00:00Z",
		},
		Body: models.Body{
			Transactions: []models.Transaction{
				{
					From:  "0x1111111111111111111111111111111111111111",
					To:    "0x2222222222222222222222222222222222222222",
					Value: 100,
					Data:  "test",
					Hash:  "0x3333333333333333333333333333333333333333333333333333333333333333",
				},
			},
		},
	}

	hash := HashBlock(block)

	// Test hash length
	if len(hash) != 64 {
		t.Errorf("Expected hash length 64, got %d", len(hash))
	}

	// Test hash consistency (same block should produce same hash)
	hash2 := HashBlock(block)
	if hash != hash2 {
		t.Errorf("Hash should be consistent, got %s and %s", hash, hash2)
	}
}
