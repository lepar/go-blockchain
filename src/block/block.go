package block

import (
	"blockchain-client/src/models"

	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

func GenerateBlock(prevBlock models.Block, transactions []models.Transaction) models.Block {
	newBlock := models.Block{
		Header: models.Header{
			BlockNumber: prevBlock.Header.BlockNumber + 1,
			PrevHash:    prevBlock.Header.Hash,
			Timestamp:   time.Now().Format(time.RFC3339),
		},
		Body: models.Body{
			Transactions: transactions,
		},
	}
	newBlock.Header.Hash = HashBlock(&newBlock)
	return newBlock
}

func HashBlock(block *models.Block) string {
	// Create a simple hash based on block data
	data := fmt.Sprintf("%d%s%s%s",
		block.Header.BlockNumber,
		block.Header.PrevHash,
		block.Header.Timestamp,
		strconv.Itoa(len(block.Body.Transactions)))

	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}
