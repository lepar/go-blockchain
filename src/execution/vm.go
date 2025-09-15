package execution

import (
	"blockchain-client/src/models"

	"fmt"
	"strconv"
	"strings"
)

// VM represents a simple virtual machine for executing smart contracts
type VM struct {
	state     *State
	callStack []models.CallFrame
}

// NewVM creates a new virtual machine instance
func NewVM(state *State) *VM {
	return &VM{
		state: state,

		callStack: make([]models.CallFrame, 0),
	}
}

// Execute executes a transaction against the current state
func (vm *VM) Execute(tx *models.Transaction) *models.ExecutionResult {
	// Create initial call frame
	frame := models.CallFrame{
		Caller: tx.From,
		Callee: tx.To,
		Value:  tx.Value,
		Data:   []byte(tx.Data),

		Storage: make(map[string]string),
		Success: true,
	}

	// Check if this is a contract creation or contract call
	if tx.To == "" || tx.To == "0x" {
		return vm.executeContractCreation(tx, &frame)
	} else if vm.state.IsContract(tx.To) {
		return vm.executeContractCall(tx, &frame)
	} else {
		return vm.executeTransfer(tx)
	}
}

// executeTransfer handles simple value transfers between accounts
func (vm *VM) executeTransfer(tx *models.Transaction) *models.ExecutionResult {
	// Check sender balance
	senderBalance := vm.state.GetBalance(tx.From)
	if senderBalance < tx.Value {
		return &models.ExecutionResult{
			Success: false,
			Error:   "insufficient balance",
		}
	}

	// Execute transfer
	vm.state.SetBalance(tx.From, senderBalance-tx.Value)
	vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+tx.Value)
	vm.state.IncrementNonce(tx.From)

	return &models.ExecutionResult{
		Success: true,

		ReturnData: []byte{},
	}
}

// executeContractCreation handles contract deployment
func (vm *VM) executeContractCreation(tx *models.Transaction, frame *models.CallFrame) *models.ExecutionResult {
	// Generate contract address
	contractAddress := fmt.Sprintf("0x%s", tx.From[2:]) + strconv.FormatUint(vm.state.GetNonce(tx.From), 16)

	// Check sender balance
	senderBalance := vm.state.GetBalance(tx.From)
	if senderBalance < tx.Value {
		return &models.ExecutionResult{
			Success: false,
			Error:   "insufficient balance",
		}
	}

	// Deploy contract
	err := vm.state.DeployContract(contractAddress, frame.Data)
	if err != nil {
		return &models.ExecutionResult{
			Success: false,
			Error:   fmt.Sprintf("contract deployment failed: %v", err),
		}
	}

	// Transfer value to contract
	vm.state.SetBalance(tx.From, senderBalance-tx.Value)
	vm.state.SetBalance(contractAddress, tx.Value)
	vm.state.IncrementNonce(tx.From)

	return &models.ExecutionResult{
		Success: true,

		ReturnData: []byte(contractAddress),
	}
}

// executeContractCall handles calls to existing contracts
func (vm *VM) executeContractCall(tx *models.Transaction, frame *models.CallFrame) *models.ExecutionResult {
	// Get contract code
	contractCode := vm.state.GetContractCode(tx.To)
	if len(contractCode) == 0 {
		return &models.ExecutionResult{
			Success: false,
			Error:   "contract not found",
		}
	}

	// Check sender balance
	senderBalance := vm.state.GetBalance(tx.From)
	if senderBalance < tx.Value {
		return &models.ExecutionResult{
			Success: false,
			Error:   "insufficient balance",
		}
	}

	// Execute contract logic (simplified)
	result := vm.executeContractLogic(tx, frame, contractCode)
	if !result.Success {
		return result
	}

	// Transfer value if any
	if tx.Value > 0 {
		vm.state.SetBalance(tx.From, senderBalance-tx.Value)
		vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+tx.Value)
	}

	vm.state.IncrementNonce(tx.From)

	return &models.ExecutionResult{
		Success: true,

		ReturnData: result.ReturnData,
	}
}

// executeContractLogic executes the actual contract bytecode
func (vm *VM) executeContractLogic(tx *models.Transaction, frame *models.CallFrame, code []byte) *models.ExecutionResult {
	// This is a simplified contract execution
	// In a real implementation, you'd have a proper bytecode interpreter

	// For contract calls, execute the transaction data (instructions)
	// For contract creation, execute the contract code
	var instructions []string
	if len(tx.Data) > 0 {
		// Contract call - execute transaction data
		instructions = strings.Split(string(tx.Data), "\n")
	} else {
		// Contract creation - execute contract code
		instructions = strings.Split(string(code), "\n")
	}

	for _, instruction := range instructions {
		instruction = strings.TrimSpace(instruction)
		if instruction == "" {
			continue
		}

		parts := strings.Fields(instruction)
		if len(parts) == 0 {
			continue
		}

		opcode := parts[0]

		switch opcode {
		case "PUSH":
			// PUSH key value - store a value
			if len(parts) >= 3 {
				key := parts[1]
				value := parts[2]
				vm.state.SetStorage(tx.To, key, value)
			}
		case "GET":
			// GET key - retrieve a value
			if len(parts) >= 2 {
				key := parts[1]
				value := vm.state.GetStorage(tx.To, key)
				frame.Return = []byte(value)
			}
		case "TRANSFER":
			// TRANSFER to amount - transfer tokens
			if len(parts) >= 3 {
				to := parts[1]
				amount, _ := strconv.ParseInt(parts[2], 10, 64)

				// For token contracts, transfer between contract storage balances
				// Get sender's balance (assuming the sender is the transaction originator)
				senderBalanceKey := "balance_" + tx.From
				senderBalanceStr := vm.state.GetStorage(tx.To, senderBalanceKey)
				senderBalance, _ := strconv.ParseInt(senderBalanceStr, 10, 64)

				if senderBalance >= amount {
					// Deduct from sender
					newSenderBalance := senderBalance - amount
					vm.state.SetStorage(tx.To, senderBalanceKey, strconv.FormatInt(newSenderBalance, 10))

					// Add to recipient
					recipientBalanceKey := "balance_" + to
					recipientBalanceStr := vm.state.GetStorage(tx.To, recipientBalanceKey)
					recipientBalance, _ := strconv.ParseInt(recipientBalanceStr, 10, 64)
					newRecipientBalance := recipientBalance + amount
					vm.state.SetStorage(tx.To, recipientBalanceKey, strconv.FormatInt(newRecipientBalance, 10))
				} else {
					// If insufficient balance, the transfer should fail
					// Return an error or do nothing (transfer fails silently)
					// For now, we'll do nothing - the transfer fails
				}
			}
		case "MINT":
			// MINT to amount - mint new tokens
			if len(parts) >= 3 {
				to := parts[1]
				amount, _ := strconv.ParseInt(parts[2], 10, 64)

				// For token contracts, store balance in contract storage
				// Key format: balance_<address>
				balanceKey := "balance_" + to
				currentBalanceStr := vm.state.GetStorage(tx.To, balanceKey)
				currentBalance, _ := strconv.ParseInt(currentBalanceStr, 10, 64)
				newBalance := currentBalance + amount
				vm.state.SetStorage(tx.To, balanceKey, strconv.FormatInt(newBalance, 10))
			}
		case "BURN":
			// BURN from amount - burn tokens
			if len(parts) >= 3 {
				from := parts[1]
				amount, _ := strconv.ParseInt(parts[2], 10, 64)

				// For token contracts, get balance from contract storage
				balanceKey := "balance_" + from
				currentBalanceStr := vm.state.GetStorage(tx.To, balanceKey)
				currentBalance, _ := strconv.ParseInt(currentBalanceStr, 10, 64)

				if currentBalance >= amount {
					newBalance := currentBalance - amount
					vm.state.SetStorage(tx.To, balanceKey, strconv.FormatInt(newBalance, 10))
				} else {
					// If insufficient balance, burn all available tokens
					vm.state.SetStorage(tx.To, balanceKey, "0")
				}
			}
		case "CREATE_POOL":
			// CREATE_POOL - create a new liquidity pool
			// This would initialize pool reserves
			vm.state.SetStorage(tx.To, "pool_initialized", "true")

		case "INITIALIZE_POOL":
			// INITIALIZE_POOL tokenA tokenB amountA amountB - initialize a new pool
			if len(parts) >= 5 {
				tokenA := parts[1]
				tokenB := parts[2]
				amountA, _ := strconv.ParseInt(parts[3], 10, 64)
				amountB, _ := strconv.ParseInt(parts[4], 10, 64)

				// Initialize pool storage
				vm.state.SetStorage(tx.To, "tokenA", tokenA)
				vm.state.SetStorage(tx.To, "tokenB", tokenB)
				vm.state.SetStorage(tx.To, "reserveA", strconv.FormatInt(amountA, 10))
				vm.state.SetStorage(tx.To, "reserveB", strconv.FormatInt(amountB, 10))
				vm.state.SetStorage(tx.To, "initialized", "true")
				vm.state.SetStorage(tx.To, "totalSupply", "0")

				// Transfer tokens to exchange
				vm.state.SetBalance(tokenA, vm.state.GetBalance(tokenA)-amountA)
				vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+amountA)
				vm.state.SetBalance(tokenB, vm.state.GetBalance(tokenB)-amountB)
				vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+amountB)
			}
		case "ADD_LIQUIDITY":
			// ADD_LIQUIDITY tokenA tokenB amountA amountB - add liquidity to pool
			if len(parts) >= 5 {
				tokenA := parts[1]
				tokenB := parts[2]
				amountA, _ := strconv.ParseInt(parts[3], 10, 64)
				amountB, _ := strconv.ParseInt(parts[4], 10, 64)

				// Get current reserves
				reserveAStr := vm.state.GetStorage(tx.To, "reserveA")
				reserveBStr := vm.state.GetStorage(tx.To, "reserveB")
				reserveA, _ := strconv.ParseInt(reserveAStr, 10, 64)
				reserveB, _ := strconv.ParseInt(reserveBStr, 10, 64)

				// Add to reserves
				newReserveA := reserveA + amountA
				newReserveB := reserveB + amountB

				vm.state.SetStorage(tx.To, "reserveA", strconv.FormatInt(newReserveA, 10))
				vm.state.SetStorage(tx.To, "reserveB", strconv.FormatInt(newReserveB, 10))

				// Transfer tokens to exchange
				vm.state.SetBalance(tokenA, vm.state.GetBalance(tokenA)-amountA)
				vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+amountA)
				vm.state.SetBalance(tokenB, vm.state.GetBalance(tokenB)-amountB)
				vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)+amountB)
			}
		case "SWAP":
			// SWAP tokenIn tokenOut amountIn - swap tokens using constant product formula
			if len(parts) >= 4 {
				tokenIn := parts[1]
				tokenOut := parts[2]
				amountIn, _ := strconv.ParseInt(parts[3], 10, 64)

				// Get current reserves - map token addresses to reserve keys
				// The reserves are stored as "reserveA" and "reserveB"
				// We need to determine which token is A and which is B
				tokenA := vm.state.GetStorage(tx.To, "tokenA")
				tokenB := vm.state.GetStorage(tx.To, "tokenB")

				var reserveInStr, reserveOutStr string
				switch tokenIn {
				case tokenA:
					reserveInStr = vm.state.GetStorage(tx.To, "reserveA")
					if tokenOut == tokenB {
						reserveOutStr = vm.state.GetStorage(tx.To, "reserveB")
					} else {
						reserveOutStr = "0" // Invalid token pair
					}
				case tokenB:
					reserveInStr = vm.state.GetStorage(tx.To, "reserveB")
					if tokenOut == tokenA {
						reserveOutStr = vm.state.GetStorage(tx.To, "reserveA")
					} else {
						reserveOutStr = "0" // Invalid token pair
					}
				default:
					reserveInStr = "0" // Invalid token
					reserveOutStr = "0"
				}

				reserveIn, _ := strconv.ParseInt(reserveInStr, 10, 64)
				reserveOut, _ := strconv.ParseInt(reserveOutStr, 10, 64)

				// Calculate amount out using constant product formula: (x * y = k)
				// amountOut = (amountIn * reserveOut) / (reserveIn + amountIn)
				amountOut := (amountIn * reserveOut) / (reserveIn + amountIn)

				// Update reserves
				newReserveIn := reserveIn + amountIn
				newReserveOut := reserveOut - amountOut

				vm.state.SetStorage(tx.To, "reserve"+tokenIn, strconv.FormatInt(newReserveIn, 10))
				vm.state.SetStorage(tx.To, "reserve"+tokenOut, strconv.FormatInt(newReserveOut, 10))

				// Transfer tokens from user to exchange (for tokenIn)
				userTokenInBalanceKey := "balance_" + tx.From
				userTokenInBalanceStr := vm.state.GetStorage(tokenIn, userTokenInBalanceKey)
				userTokenInBalance, _ := strconv.ParseInt(userTokenInBalanceStr, 10, 64)
				newUserTokenInBalance := userTokenInBalance - amountIn
				vm.state.SetStorage(tokenIn, userTokenInBalanceKey, strconv.FormatInt(newUserTokenInBalance, 10))

				// Transfer tokens from exchange to user (for tokenOut)
				userTokenOutBalanceKey := "balance_" + tx.From
				userTokenOutBalanceStr := vm.state.GetStorage(tokenOut, userTokenOutBalanceKey)
				userTokenOutBalance, _ := strconv.ParseInt(userTokenOutBalanceStr, 10, 64)
				newUserTokenOutBalance := userTokenOutBalance + amountOut
				vm.state.SetStorage(tokenOut, userTokenOutBalanceKey, strconv.FormatInt(newUserTokenOutBalance, 10))

				// Store swap info
				vm.state.SetStorage(tx.To, "last_swap", fmt.Sprintf("%s->%s:%d->%d", tokenIn, tokenOut, amountIn, amountOut))
			}
		case "GET_POOL_INFO":
			// GET_POOL_INFO - return pool information
			tokenA := vm.state.GetStorage(tx.To, "tokenA")
			tokenB := vm.state.GetStorage(tx.To, "tokenB")
			reserveA := vm.state.GetStorage(tx.To, "reserveA")
			reserveB := vm.state.GetStorage(tx.To, "reserveB")
			initialized := vm.state.GetStorage(tx.To, "initialized")

			poolInfo := fmt.Sprintf("tokenA:%s,tokenB:%s,reserveA:%s,reserveB:%s,initialized:%s",
				tokenA, tokenB, reserveA, reserveB, initialized)
			frame.Return = []byte(poolInfo)
		case "GET_PRICE":
			// GET_PRICE - calculate current price of tokenA in terms of tokenB
			reserveAStr := vm.state.GetStorage(tx.To, "reserveA")
			reserveBStr := vm.state.GetStorage(tx.To, "reserveB")
			reserveA, _ := strconv.ParseInt(reserveAStr, 10, 64)
			reserveB, _ := strconv.ParseInt(reserveBStr, 10, 64)

			var price float64
			if reserveA > 0 {
				price = float64(reserveB) / float64(reserveA)
			} else {
				price = 0
			}

			priceStr := fmt.Sprintf("%.6f", price)
			frame.Return = []byte(priceStr)
		case "TRANSFER_TOKENS":
			// TRANSFER_TOKENS token to amount - transfer tokens from exchange to user
			if len(parts) >= 4 {
				_ = parts[1] // token address (not used in this simplified implementation)
				to := parts[2]
				amount, _ := strconv.ParseInt(parts[3], 10, 64)

				// Transfer tokens from exchange to user
				vm.state.SetBalance(tx.To, vm.state.GetBalance(tx.To)-amount)
				vm.state.SetBalance(to, vm.state.GetBalance(to)+amount)
			}
		case "GET_RESERVES":
			// GET_RESERVES - return current reserves
			reserveA := vm.state.GetStorage(tx.To, "reserveA")
			reserveB := vm.state.GetStorage(tx.To, "reserveB")

			reserves := fmt.Sprintf("reserveA:%s,reserveB:%s", reserveA, reserveB)
			frame.Return = []byte(reserves)
		}
	}

	return &models.ExecutionResult{
		Success:    true,
		ReturnData: frame.Return,
	}
}

// GetCallStack returns the current call stack
func (vm *VM) GetCallStack() []models.CallFrame {
	return vm.callStack
}
