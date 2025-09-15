package smartcontracts

import (
	"strconv"
)

// CreateToken creates a new token contract
func CreateToken(symbol string, decimals int, totalSupply int64) string {
	// This would be the bytecode for the token contract
	// In our simple VM, we use a text-based instruction set
	code := `PUSH symbol ` + symbol + `
PUSH decimals ` + strconv.Itoa(decimals) + `
PUSH totalSupply ` + strconv.FormatInt(totalSupply, 10) + `
MINT 0x1234567890123456789012345678901234567890 ` + strconv.FormatInt(totalSupply, 10)

	return code
}

// transferToken transfers tokens between accounts
func TransferToken(from, to string, amount int64) string {
	code := `TRANSFER ` + to + ` ` + strconv.FormatInt(amount, 10)
	return code
}

// getTokenBalance gets the balance of an account
func GetTokenBalance(address string) string {
	code := `GET balance_` + address
	return code
}

// MintToken mints new tokens to an address
func MintToken(to string, amount int64) string {
	code := `MINT ` + to + ` ` + strconv.FormatInt(amount, 10)
	return code
}
