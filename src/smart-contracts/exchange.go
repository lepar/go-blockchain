package smartcontracts

import (
	"strconv"
)

// CreateExchange creates a new exchange contract
func CreateExchange() string {
	// Exchange contract bytecode
	code := `PUSH exchange_type exchange
PUSH initialized false
PUSH tokenA ""
PUSH tokenB ""
PUSH reserveA 0
PUSH reserveB 0
PUSH totalSupply 0
PUSH fee 30
PUSH feeDenominator 10000`

	return code
}

// InitializePool initializes a pool with two tokens
func InitializePool(tokenA, tokenB string, amountA, amountB int64) string {
	code := `INITIALIZE_POOL ` + tokenA + ` ` + tokenB + ` ` + strconv.FormatInt(amountA, 10) + ` ` + strconv.FormatInt(amountB, 10)
	return code
}

// AddLiquidity adds liquidity to the pool
func AddLiquidity(tokenA, tokenB string, amountA, amountB int64) string {
	code := `ADD_LIQUIDITY ` + tokenA + ` ` + tokenB + ` ` + strconv.FormatInt(amountA, 10) + ` ` + strconv.FormatInt(amountB, 10)
	return code
}

// SwapTokens swaps tokens using constant product formula (x * y = k)
func SwapTokens(tokenIn, tokenOut string, amountIn int64) string {
	code := `SWAP ` + tokenIn + ` ` + tokenOut + ` ` + strconv.FormatInt(amountIn, 10)
	return code
}

// GetPoolInfo gets information about the pool
func GetPoolInfo() string {
	code := `GET_POOL_INFO`
	return code
}

// GetPrice calculates the current price of tokenA in terms of tokenB
func GetPrice() string {
	code := `GET_PRICE`
	return code
}

// TransferTokens transfers tokens from exchange to user
func TransferTokens(token, to string, amount int64) string {
	code := `TRANSFER_TOKENS ` + token + ` ` + to + ` ` + strconv.FormatInt(amount, 10)
	return code
}

// GetReserves gets the current reserves of both tokens
func GetReserves() string {
	code := `GET_RESERVES`
	return code
}
