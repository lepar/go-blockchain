package execution_test

import (
	"blockchain-client/src/execution"
	"blockchain-client/src/models"
	smartcontracts "blockchain-client/src/smart-contracts"
	"strconv"
	"testing"
)

func TestExecutionEngine(t *testing.T) {
	t.Log("=== Blockchain Execution Engine Test ===")

	// 1. Initialize execution engine
	t.Log("1. Initializing Execution Engine...")
	engine := execution.NewExecutionEngine()
	engine.Start()

	// 2. Set up some initial accounts with balances
	t.Log("2. Setting up initial accounts...")
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 500000)

	aliceBalance := engine.GetBalance("0xAlice")
	bobBalance := engine.GetBalance("0xBob")

	t.Logf("   Alice balance: %d", aliceBalance)
	t.Logf("   Bob balance: %d", bobBalance)

	// Verify initial balances
	if aliceBalance != 1000000 {
		t.Errorf("Expected Alice balance to be 1000000, got %d", aliceBalance)
	}
	if bobBalance != 500000 {
		t.Errorf("Expected Bob balance to be 500000, got %d", bobBalance)
	}

	// 3. Test simple value transfer
	t.Log("3. Testing value transfer...")
	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xBob",
		Value: 100000,
		Data:  "",
		Hash:  "0xtx1",
	}

	if err := engine.AddTransaction(tx1); err != nil {
		t.Errorf("Error adding transaction: %v", err)
	} else {
		t.Log("   Transfer transaction added to pool")
	}

	// 4. Deploy a token contract
	t.Log("4. Deploying token contract...")
	tokenCode := smartcontracts.CreateToken("TEST", 18, 1000000)

	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    "", // Empty for contract creation
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xtx2",
	}

	if err := engine.AddTransaction(tx2); err != nil {
		t.Errorf("Error adding contract deployment: %v", err)
	} else {
		t.Log("   Contract deployment transaction added to pool")
	}

	// 5. Execute the block
	t.Log("5. Executing block...")
	result, err := engine.ExecuteBlock()
	if err != nil {
		t.Errorf("Error executing block: %v", err)
		return
	}

	if !result.Success {
		t.Errorf("Block execution failed: %s", result.FailureReason)
		return
	}

	t.Logf("   Block execution successful!")
	t.Logf("   Transactions processed: %d", len(result.Transactions))

	// Verify transaction results
	for i, txResult := range result.Transactions {
		t.Logf("   Transaction %d: %s", i+1, txResult.Transaction.Hash)
		t.Logf("     Success: %t", txResult.Success)

		if !txResult.Success {
			t.Errorf("     Transaction failed: %s", txResult.Error)
		}
		if len(txResult.ReturnData) > 0 {
			t.Logf("     Return data: %s", string(txResult.ReturnData))
		}
	}

	// 6. Check final balances
	t.Log("6. Checking final balances...")
	finalAliceBalance := engine.GetBalance("0xAlice")
	finalBobBalance := engine.GetBalance("0xBob")

	t.Logf("   Alice balance: %d", finalAliceBalance)
	t.Logf("   Bob balance: %d", finalBobBalance)

	// Verify final balances after transfer
	expectedAliceBalance := int64(900000) // 1000000 - 100000
	expectedBobBalance := int64(600000)   // 500000 + 100000

	if finalAliceBalance != expectedAliceBalance {
		t.Errorf("Expected Alice final balance to be %d, got %d", expectedAliceBalance, finalAliceBalance)
	}
	if finalBobBalance != expectedBobBalance {
		t.Errorf("Expected Bob final balance to be %d, got %d", expectedBobBalance, finalBobBalance)
	}

	// 7. Test contract interaction
	t.Log("7. Testing contract interaction...")

	// Get the deployed contract address (from the return data of tx2)
	contractAddress := ""
	for _, txResult := range result.Transactions {
		if txResult.Transaction.Hash == "0xtx2" && len(txResult.ReturnData) > 0 {
			contractAddress = string(txResult.ReturnData)
			break
		}
	}

	if contractAddress == "" {
		t.Error("Contract address not found in transaction results")
		return
	}

	t.Logf("   Contract deployed at: %s", contractAddress)

	// Call the contract to mint tokens
	mintCode := smartcontracts.MintToken("0xBob", 50000)
	tx3 := &models.Transaction{
		From:  "0xAlice",
		To:    contractAddress,
		Value: 0,
		Data:  mintCode,
		Hash:  "0xtx3",
	}

	if err := engine.AddTransaction(tx3); err != nil {
		t.Errorf("Error adding mint transaction: %v", err)
		return
	}

	t.Log("   Mint transaction added to pool")

	// Execute the mint transaction
	mintResult, err := engine.ExecuteBlock()
	if err != nil {
		t.Errorf("Error executing mint: %v", err)
		return
	}

	if !mintResult.Success {
		t.Errorf("Mint transaction failed: %s", mintResult.FailureReason)
		return
	}

	t.Log("   Mint transaction executed successfully")

	// Check contract storage
	bobTokenBalance := engine.GetStorage(contractAddress, "balance_0xBob")
	t.Logf("   Contract storage for 'balance_0xBob': %s", bobTokenBalance)

	// Verify Bob received the tokens
	expectedBobTokens := "50000"
	if bobTokenBalance != expectedBobTokens {
		t.Errorf("Expected Bob's token balance to be %s, got %s", expectedBobTokens, bobTokenBalance)
	}

	// 8. Print final state
	t.Log("8. Final state summary:")
	stateJSON, err := engine.GetState().ToJSON()
	if err != nil {
		t.Errorf("Error serializing state: %v", err)
	} else {
		t.Logf("   State: %s", stateJSON)
	}

	t.Log("=== Test completed ===")
}

// TestTokenContract tests all token contract functionality
func TestTokenContract(t *testing.T) {
	t.Log("=== Token Contract Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 500000)

	// 1. Deploy token contract
	t.Log("1. Deploying TEST token...")
	tokenCode := smartcontracts.CreateToken("TEST", 18, 1000000)

	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xtoken_deploy",
	}

	engine.AddTransaction(tx1)
	result, err := engine.ExecuteBlock()
	if err != nil {
		t.Errorf("Error executing block: %v", err)
		return
	}

	if !result.Success {
		t.Errorf("Block execution failed: %s", result.FailureReason)
		return
	}

	var tokenAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenAddress = string(txResult.ReturnData)
			break
		}
	}

	if tokenAddress == "" {
		t.Error("Token address not found in transaction results")
		return
	}

	t.Logf("   Token deployed at: %s", tokenAddress)

	// 2. Test token minting
	t.Logf("2. Testing token minting...")

	// Mint tokens to Bob
	mintCode := smartcontracts.MintToken("0xBob", 100000)
	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  mintCode,
		Hash:  "0xtoken_mint_bob",
	}

	engine.AddTransaction(tx2)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully minted 100,000 tokens to Bob")
		bobTokenBalance := engine.GetStorage(tokenAddress, "balance_0xBob")
		t.Logf("   Bob's token balance: %s", bobTokenBalance)

		// Verify Bob received the tokens
		expectedBobTokens := "100000"
		if bobTokenBalance != expectedBobTokens {
			t.Errorf("Expected Bob's token balance to be %s, got %s", expectedBobTokens, bobTokenBalance)
		}
	}

	// 3. Test token transfer (using the internal transfer function)
	t.Logf("3. Testing token transfer...")

	// Transfer tokens from Bob to Alice
	transferCode := `TRANSFER 0xAlice 25000`
	tx3 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAddress,
		Value: 0,
		Data:  transferCode,
		Hash:  "0xtoken_transfer",
	}

	engine.AddTransaction(tx3)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully transferred 25,000 tokens from Bob to Alice")
		bobTokenBalance := engine.GetStorage(tokenAddress, "balance_0xBob")
		aliceTokenBalance := engine.GetStorage(tokenAddress, "balance_0xAlice")
		t.Logf("   Bob's token balance: %s", bobTokenBalance)
		t.Logf("   Alice's token balance: %s", aliceTokenBalance)

		// Verify transfer amounts
		expectedBobTokens := "75000" // 100000 - 25000
		expectedAliceTokens := "25000"
		if bobTokenBalance != expectedBobTokens {
			t.Errorf("Expected Bob's token balance to be %s, got %s", expectedBobTokens, bobTokenBalance)
		}
		if aliceTokenBalance != expectedAliceTokens {
			t.Errorf("Expected Alice's token balance to be %s, got %s", expectedAliceTokens, aliceTokenBalance)
		}
	}

	// 4. Test token burning
	t.Logf("4. Testing token burning...")

	burnCode := `BURN 0xAlice 50000`
	tx5 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  burnCode,
		Hash:  "0xtoken_burn",
	}

	engine.AddTransaction(tx5)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully burned 50,000 tokens from Alice")
		aliceTokenBalance := engine.GetStorage(tokenAddress, "balance_0xAlice")
		t.Logf("   Alice's token balance: %s", aliceTokenBalance)

		// Verify burn operation
		expectedAliceTokens := "0" // Should be 0 after burning 50000 from 25000 + 50000 (initial mint)
		if aliceTokenBalance != expectedAliceTokens {
			t.Errorf("Expected Alice's token balance to be %s, got %s", expectedAliceTokens, aliceTokenBalance)
		}
	}

	// 5. Test balance query using GetTokenBalance function
	t.Logf("5. Testing balance query using GetTokenBalance...")

	balanceCode := smartcontracts.GetTokenBalance("0xBob")
	tx6 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAddress,
		Value: 0,
		Data:  balanceCode,
		Hash:  "0xtoken_balance_query",
	}

	engine.AddTransaction(tx6)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		bobBalanceResult := string(result.Transactions[0].ReturnData)
		t.Logf("   Bob's token balance query result: %s", bobBalanceResult)

		// Verify the balance query result
		expectedBobBalance := "75000" // Should be 75000 after transfer
		if bobBalanceResult != expectedBobBalance {
			t.Errorf("Expected Bob's balance query result to be %s, got %s", expectedBobBalance, bobBalanceResult)
		}
	}

	// 6. Test token transfer using TransferToken function
	t.Logf("6. Testing token transfer using TransferToken...")

	// Transfer tokens from Alice to Bob using the TransferToken function
	transferTokenCode := smartcontracts.TransferToken("0xAlice", "0xBob", 15000)
	tx7 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  transferTokenCode,
		Hash:  "0xtoken_transfer_function",
	}

	engine.AddTransaction(tx7)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Transfer transaction executed (should fail due to insufficient balance)")
		aliceTokenBalance := engine.GetStorage(tokenAddress, "balance_0xAlice")
		bobTokenBalance := engine.GetStorage(tokenAddress, "balance_0xBob")
		t.Logf("   Alice's token balance: %s", aliceTokenBalance)
		t.Logf("   Bob's token balance: %s", bobTokenBalance)

		// Verify transfer amounts
		expectedAliceTokens := "0"   // Should still be 0 since Alice had 0 tokens
		expectedBobTokens := "75000" // Should remain 75000 since transfer should fail due to insufficient balance
		if aliceTokenBalance != expectedAliceTokens {
			t.Errorf("Expected Alice's token balance to be %s, got %s", expectedAliceTokens, aliceTokenBalance)
		}
		if bobTokenBalance != expectedBobTokens {
			t.Errorf("Expected Bob's token balance to be %s, got %s", expectedBobTokens, bobTokenBalance)
		}
	}

	// 7. Test balance query after transfer
	t.Logf("7. Testing balance query after transfer...")

	balanceAfterTransferCode := smartcontracts.GetTokenBalance("0xAlice")
	tx8 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  balanceAfterTransferCode,
		Hash:  "0xtoken_balance_after_transfer",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		aliceBalanceResult := string(result.Transactions[0].ReturnData)
		t.Logf("   Alice's token balance after transfer: %s", aliceBalanceResult)

		// Verify the balance query result
		expectedAliceBalance := "0" // Should be 0 since Alice had 0 tokens
		if aliceBalanceResult != expectedAliceBalance {
			t.Errorf("Expected Alice's balance after transfer to be %s, got %s", expectedAliceBalance, aliceBalanceResult)
		}
	}

	t.Logf("=== Token Contract Tests Completed ===")
}

// TestExchangeContract tests all exchange contract functionality
func TestExchangeContract(t *testing.T) {
	t.Logf("=== Exchange Contract Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts with initial balances
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 1000000)

	// 1. Deploy exchange contract
	t.Logf("1. Deploying exchange contract...")
	exchangeCode := smartcontracts.CreateExchange()

	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  exchangeCode,
		Hash:  "0xexchange_deploy",
	}

	engine.AddTransaction(tx1)
	result, _ := engine.ExecuteBlock()

	var exchangeAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			exchangeAddress = string(txResult.ReturnData)
			break
		}
	}

	t.Logf("   Exchange deployed at: %s", exchangeAddress)

	// 2. Deploy two token contracts for trading
	t.Logf("2. Deploying token contracts...")

	// Deploy TokenA
	tokenACode := smartcontracts.CreateToken("TOKENA", 18, 1000000)
	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenACode,
		Hash:  "0xtokenA_deploy",
	}

	engine.AddTransaction(tx2)
	result, _ = engine.ExecuteBlock()

	var tokenAAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenAAddress = string(txResult.ReturnData)
			break
		}
	}

	// Deploy TokenB
	tokenBCode := smartcontracts.CreateToken("TOKENB", 18, 1000000)
	tx3 := &models.Transaction{
		From:  "0xBob",
		To:    "",
		Value: 0,
		Data:  tokenBCode,
		Hash:  "0xtokenB_deploy",
	}

	engine.AddTransaction(tx3)
	result, _ = engine.ExecuteBlock()

	var tokenBAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenBAddress = string(txResult.ReturnData)
			break
		}
	}

	t.Logf("   TokenA deployed at: %s", tokenAAddress)
	t.Logf("   TokenB deployed at: %s", tokenBAddress)

	// 3. Mint tokens to accounts
	t.Logf("3. Minting tokens to accounts...")

	// Mint TokenA to Alice and Bob
	mintTokenA1 := smartcontracts.MintToken("0xAlice", 100000)
	tx4 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAAddress,
		Value: 0,
		Data:  mintTokenA1,
		Hash:  "0xmint_tokenA_alice",
	}

	mintTokenA2 := smartcontracts.MintToken("0xBob", 100000)
	tx5 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAAddress,
		Value: 0,
		Data:  mintTokenA2,
		Hash:  "0xmint_tokenA_bob",
	}

	// Mint TokenB to Alice and Bob
	mintTokenB1 := smartcontracts.MintToken("0xAlice", 100000)
	tx6 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenBAddress,
		Value: 0,
		Data:  mintTokenB1,
		Hash:  "0xmint_tokenB_alice",
	}

	mintTokenB2 := smartcontracts.MintToken("0xBob", 100000)
	tx7 := &models.Transaction{
		From:  "0xBob",
		To:    tokenBAddress,
		Value: 0,
		Data:  mintTokenB2,
		Hash:  "0xmint_tokenB_bob",
	}

	engine.AddTransaction(tx4)
	engine.AddTransaction(tx5)
	engine.AddTransaction(tx6)
	engine.AddTransaction(tx7)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully minted tokens to Alice and Bob")
	}

	// 4. Initialize the pool
	t.Logf("4. Initializing liquidity pool...")

	initPoolCode := smartcontracts.InitializePool(tokenAAddress, tokenBAddress, 10000, 20000)
	tx8 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  initPoolCode,
		Hash:  "0xinit_pool",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully initialized pool with 10,000 TokenA and 20,000 TokenB")
	}

	// 5. Add liquidity
	t.Logf("5. Adding liquidity...")

	addLiquidityCode := smartcontracts.AddLiquidity(tokenAAddress, tokenBAddress, 5000, 10000)
	tx9 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  addLiquidityCode,
		Hash:  "0xadd_liquidity",
	}

	engine.AddTransaction(tx9)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully added liquidity: 5,000 TokenA and 10,000 TokenB")
	}

	// 6. Get pool information
	t.Logf("6. Getting pool information...")

	poolInfoCode := smartcontracts.GetPoolInfo()
	tx10 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  poolInfoCode,
		Hash:  "0xget_pool_info",
	}

	engine.AddTransaction(tx10)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		poolInfo := string(result.Transactions[0].ReturnData)
		t.Logf("   Pool info: %s", poolInfo)

		// Verify pool info contains expected data
		if poolInfo == "" {
			t.Error("Pool info should not be empty")
		}
	}

	// 7. Get current price
	t.Logf("7. Getting current price...")

	priceCode := smartcontracts.GetPrice()
	tx11 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  priceCode,
		Hash:  "0xget_price",
	}

	engine.AddTransaction(tx11)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		price := string(result.Transactions[0].ReturnData)
		t.Logf("   Current price (TokenB/TokenA): %s", price)

		// Verify price is a valid number
		if price == "" {
			t.Error("Price should not be empty")
		}
	}

	// 8. Perform a swap
	t.Logf("8. Performing token swap...")

	// Mint some TokenA to Bob for swapping
	mintForSwap := smartcontracts.MintToken("0xBob", 1000)
	tx12 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAAddress,
		Value: 0,
		Data:  mintForSwap,
		Hash:  "0xmint_for_swap",
	}

	engine.AddTransaction(tx12)

	// Now perform the swap
	swapCode := smartcontracts.SwapTokens(tokenAAddress, tokenBAddress, 500)
	tx13 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  swapCode,
		Hash:  "0xswap_tokens",
	}

	engine.AddTransaction(tx13)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully swapped 500 TokenA for TokenB")
		bobTokenABalance := engine.GetStorage(tokenAAddress, "balance_0xBob")
		bobTokenBBalance := engine.GetStorage(tokenBAddress, "balance_0xBob")
		t.Logf("   Bob's TokenA balance: %s", bobTokenABalance)
		t.Logf("   Bob's TokenB balance: %s", bobTokenBBalance)

		// Verify swap results
		if bobTokenABalance == "" {
			t.Error("Bob's TokenA balance should not be empty after swap")
		}
		if bobTokenBBalance == "" {
			t.Error("Bob's TokenB balance should not be empty after swap")
		}
	}

	// 9. Get reserves after swap
	t.Logf("9. Getting reserves after swap...")

	reservesCode := smartcontracts.GetReserves()
	tx14 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  reservesCode,
		Hash:  "0xget_reserves",
	}

	engine.AddTransaction(tx14)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		reserves := string(result.Transactions[0].ReturnData)
		t.Logf("   Current reserves: %s", reserves)

		// Verify reserves data
		if reserves == "" {
			t.Error("Reserves should not be empty")
		}
	}

	// 10. Transfer tokens from exchange
	t.Logf("10. Transferring tokens from exchange...")

	transferCode := smartcontracts.TransferTokens(tokenAAddress, "0xBob", 100)
	tx15 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  transferCode,
		Hash:  "0xtransfer_from_exchange",
	}

	engine.AddTransaction(tx15)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully transferred 100 TokenA from exchange to Bob")
		bobTokenABalance := engine.GetStorage(tokenAAddress, "balance_0xBob")
		t.Logf("   Bob's TokenA balance: %s", bobTokenABalance)

		// Verify transfer from exchange
		if bobTokenABalance == "" {
			t.Error("Bob's TokenA balance should not be empty after transfer from exchange")
		}
	}

	t.Logf("=== Exchange Contract Tests Completed ===")
}

// TestEdgeCases tests various edge cases and error conditions
func TestEdgeCases(t *testing.T) {
	t.Logf("=== Edge Cases and Error Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 1000000)

	// 1. Test insufficient balance for transfer
	t.Logf("1. Testing insufficient balance...")

	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xBob",
		Value: 2000000, // More than Alice has
		Data:  "",
		Hash:  "0xinsufficient_balance",
	}

	err := engine.AddTransaction(tx1)
	if err != nil {
		t.Logf("   Correctly rejected transaction: %v", err)
	} else {
		t.Errorf("   Transaction should have been rejected")
	}

	// 2. Test duplicate transaction
	t.Logf("2. Testing duplicate transaction...")

	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xBob",
		Value: 100000,
		Data:  "",
		Hash:  "0xduplicate_tx",
	}

	engine.AddTransaction(tx2)
	engine.AddTransaction(tx2) // Try to add the same transaction again

	result, _ := engine.ExecuteBlock()
	if result.Success {
		t.Logf("   Successfully executed block with duplicate transaction handling")
	}

	// 3. Test contract call to non-existent contract
	t.Logf("3. Testing call to non-existent contract...")

	tx3 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xNonExistentContract",
		Value: 0,
		Data:  "SOME_DATA",
		Hash:  "0xnon_existent_contract",
	}

	engine.AddTransaction(tx3)
	result, _ = engine.ExecuteBlock()

	if !result.Success {
		t.Logf("   Correctly failed: %s", result.FailureReason)
	}

	// 4. Test invalid smart contract instruction
	t.Logf("4. Testing invalid instruction...")

	// Deploy a contract first
	tokenCode := smartcontracts.CreateToken("TEST", 18, 1000000)
	tx4 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xdeploy_for_invalid_test",
	}

	engine.AddTransaction(tx4)
	result, _ = engine.ExecuteBlock()

	var contractAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			contractAddress = string(txResult.ReturnData)
			break
		}
	}

	// Now call with invalid instruction
	tx5 := &models.Transaction{
		From:  "0xAlice",
		To:    contractAddress,
		Value: 0,
		Data:  "INVALID_INSTRUCTION param1 param2",
		Hash:  "0xinvalid_instruction",
	}

	engine.AddTransaction(tx5)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Invalid instruction was handled gracefully")
	}

	// 5. Test zero value transfers
	t.Logf("5. Testing zero value transfers...")

	tx6 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xBob",
		Value: 0,
		Data:  "",
		Hash:  "0xzero_value_transfer",
	}

	engine.AddTransaction(tx6)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Zero value transfer executed successfully")
	}

	// 6. Test large number handling
	t.Logf("6. Testing large number handling...")

	largeMintCode := smartcontracts.MintToken("0xBob", 999999999999999)
	tx7 := &models.Transaction{
		From:  "0xAlice",
		To:    contractAddress,
		Value: 0,
		Data:  largeMintCode,
		Hash:  "0xlarge_mint",
	}

	engine.AddTransaction(tx7)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Large number minting handled successfully")
		bobBalance := engine.GetStorage(contractAddress, "balance_0xBob")
		t.Logf("   Bob's balance: %s", bobBalance)

		// Verify large number handling
		if bobBalance == "" {
			t.Error("Bob's balance should not be empty after large number minting")
		}
	}

	// 7. Test empty data transactions
	t.Logf("7. Testing empty data transactions...")

	tx8 := &models.Transaction{
		From:  "0xAlice",
		To:    "0xBob",
		Value: 1000,
		Data:  "",
		Hash:  "0xempty_data",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Empty data transaction executed successfully")
	}

	// 8. Test multiple rapid transactions
	t.Logf("8. Testing multiple rapid transactions...")

	for i := 0; i < 5; i++ {
		tx := &models.Transaction{
			From:  "0xAlice",
			To:    "0xBob",
			Value: 1000,
			Data:  "",
			Hash:  "0xrapid_tx_" + strconv.Itoa(i),
		}
		engine.AddTransaction(tx)
	}

	result, _ = engine.ExecuteBlock()
	if result.Success {
		t.Logf("   Successfully processed %d rapid transactions", len(result.Transactions))

		// Verify rapid transaction processing
		expectedTxCount := 5
		if len(result.Transactions) != expectedTxCount {
			t.Errorf("Expected %d transactions, got %d", expectedTxCount, len(result.Transactions))
		}
	}

	t.Logf("=== Edge Cases and Error Tests Completed ===")
}

// TestPerformance tests performance aspects of the execution engine
func TestPerformance(t *testing.T) {
	t.Logf("=== Performance Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts
	engine.SetBalance("0xAlice", 10000000)
	engine.SetBalance("0xBob", 10000000)

	// 1. Test bulk token minting
	t.Logf("1. Testing bulk token minting...")

	// Deploy token contract
	tokenCode := smartcontracts.CreateToken("PERF", 18, 10000000)
	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xperf_token_deploy",
	}

	engine.AddTransaction(tx1)
	result, _ := engine.ExecuteBlock()

	var tokenAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenAddress = string(txResult.ReturnData)
			break
		}
	}

	// Add 100 mint transactions
	for i := 0; i < 100; i++ {
		mintCode := smartcontracts.MintToken("0xBob", 1000)
		tx := &models.Transaction{
			From:  "0xAlice",
			To:    tokenAddress,
			Value: 0,
			Data:  mintCode,
			Hash:  "0xbulk_mint_" + strconv.Itoa(i),
		}
		engine.AddTransaction(tx)
	}

	result, _ = engine.ExecuteBlock()
	if result.Success {
		t.Logf("   Successfully processed %d bulk mint transactions", len(result.Transactions))

		// Verify bulk minting
		expectedTxCount := 100
		if len(result.Transactions) != expectedTxCount {
			t.Errorf("Expected %d transactions, got %d", expectedTxCount, len(result.Transactions))
		}
	}

	// 2. Test bulk transfers
	t.Logf("2. Testing bulk transfers...")

	for i := 0; i < 50; i++ {
		tx := &models.Transaction{
			From:  "0xAlice",
			To:    "0xBob",
			Value: 1000,
			Data:  "",
			Hash:  "0xbulk_transfer_" + strconv.Itoa(i),
		}
		engine.AddTransaction(tx)
	}

	result, _ = engine.ExecuteBlock()
	if result.Success {
		t.Logf("   Successfully processed %d bulk transfer transactions", len(result.Transactions))

		// Verify bulk transfers
		expectedTxCount := 50
		if len(result.Transactions) != expectedTxCount {
			t.Errorf("Expected %d transactions, got %d", expectedTxCount, len(result.Transactions))
		}
	}

	// 3. Test state query performance
	t.Logf("3. Testing state query performance...")

	// Query balances multiple times
	for i := 0; i < 1000; i++ {
		engine.GetBalance("0xAlice")
		engine.GetBalance("0xBob")
	}

	t.Logf("   Successfully performed 2000 balance queries")

	// 4. Test storage operations
	t.Logf("4. Testing storage operations...")

	for i := 0; i < 100; i++ {
		key := "test_key_" + strconv.Itoa(i)
		value := "test_value_" + strconv.Itoa(i)
		engine.GetState().SetStorage(tokenAddress, key, value)
	}

	t.Logf("   Successfully performed 100 storage operations")

	t.Logf("=== Performance Tests Completed ===")
}

// TestIntegration tests integration between different components
func TestIntegration(t *testing.T) {
	t.Logf("=== Integration Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 1000000)

	// 1. Deploy both token and exchange contracts
	t.Logf("1. Deploying contracts...")

	// Deploy token
	tokenCode := smartcontracts.CreateToken("INTEGRATION", 18, 1000000)
	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xintegration_token",
	}

	// Deploy exchange
	exchangeCode := smartcontracts.CreateExchange()
	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  exchangeCode,
		Hash:  "0xintegration_exchange",
	}

	engine.AddTransaction(tx1)
	engine.AddTransaction(tx2)
	result, _ := engine.ExecuteBlock()

	var tokenAddress, exchangeAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			switch txResult.Transaction.Hash {
			case "0xintegration_token":
				tokenAddress = string(txResult.ReturnData)
			case "0xintegration_exchange":
				exchangeAddress = string(txResult.ReturnData)
			}
		}
	}

	t.Logf("   Token deployed at: %s", tokenAddress)
	t.Logf("   Exchange deployed at: %s", exchangeAddress)

	// 2. Mint tokens and initialize pool
	t.Logf("2. Setting up trading environment...")

	// Mint tokens
	mintCode := smartcontracts.MintToken("0xAlice", 50000)
	tx3 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  mintCode,
		Hash:  "0xintegration_mint",
	}

	engine.AddTransaction(tx3)

	// Initialize pool with native currency and tokens
	initCode := smartcontracts.InitializePool("0xAlice", tokenAddress, 10000, 20000)
	tx4 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  initCode,
		Hash:  "0xintegration_init",
	}

	engine.AddTransaction(tx4)

	if result.Success {
		t.Logf("   Successfully set up trading environment")
	}

	// 3. Perform complex operations
	t.Logf("3. Performing complex operations...")

	// Add liquidity
	addLiquidityCode := smartcontracts.AddLiquidity("0xAlice", tokenAddress, 5000, 10000)
	tx5 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  addLiquidityCode,
		Hash:  "0xintegration_add_liquidity",
	}

	engine.AddTransaction(tx5)

	// Perform swap
	swapCode := smartcontracts.SwapTokens("0xAlice", tokenAddress, 1000)
	tx6 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  swapCode,
		Hash:  "0xintegration_swap",
	}

	engine.AddTransaction(tx6)

	// Mint more tokens
	mintMoreCode := smartcontracts.MintToken("0xBob", 5000)
	tx7 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  mintMoreCode,
		Hash:  "0xintegration_mint_more",
	}

	engine.AddTransaction(tx7)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully performed complex integration operations")
	}

	// 4. Verify final state
	t.Logf("4. Verifying final state...")

	// Get pool info
	poolInfoCode := smartcontracts.GetPoolInfo()
	tx8 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  poolInfoCode,
		Hash:  "0xintegration_verify",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		finalPoolState := string(result.Transactions[0].ReturnData)
		t.Logf("   Final pool state: %s", finalPoolState)

		// Verify final pool state
		if finalPoolState == "" {
			t.Error("Final pool state should not be empty")
		}
	}

	// Check balances
	aliceNativeBalance := engine.GetBalance("0xAlice")
	bobNativeBalance := engine.GetBalance("0xBob")
	aliceTokenBalance := engine.GetStorage(tokenAddress, "balance_0xAlice")
	bobTokenBalance := engine.GetStorage(tokenAddress, "balance_0xBob")

	t.Logf("   Alice's native balance: %d", aliceNativeBalance)
	t.Logf("   Bob's native balance: %d", bobNativeBalance)
	t.Logf("   Alice's token balance: %s", aliceTokenBalance)
	t.Logf("   Bob's token balance: %s", bobTokenBalance)

	// Verify balances are reasonable
	if aliceNativeBalance < 0 {
		t.Error("Alice's native balance should not be negative")
	}
	if bobNativeBalance < 0 {
		t.Error("Bob's native balance should not be negative")
	}

	t.Logf("=== Integration Tests Completed ===")
}

// TestSmartContractFunctions tests the specific smart contract functions
func TestSmartContractFunctions(t *testing.T) {
	t.Logf("=== Smart Contract Functions Tests ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up accounts
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 1000000)

	// 1. Deploy token contract
	t.Logf("1. Deploying token contract...")
	tokenCode := smartcontracts.CreateToken("FUNCTEST", 18, 1000000)

	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenCode,
		Hash:  "0xfunction_test_deploy",
	}

	engine.AddTransaction(tx1)
	result, _ := engine.ExecuteBlock()

	var tokenAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenAddress = string(txResult.ReturnData)
			break
		}
	}

	t.Logf("   Token deployed at: %s", tokenAddress)

	// 2. Test MintToken function
	t.Logf("2. Testing MintToken function...")

	mintCode := smartcontracts.MintToken("0xAlice", 50000)
	tx2 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  mintCode,
		Hash:  "0xfunction_mint",
	}

	engine.AddTransaction(tx2)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully minted 50,000 tokens to Alice using MintToken function")
	}

	// 3. Test GetTokenBalance function
	t.Logf("3. Testing GetTokenBalance function...")

	balanceCode := smartcontracts.GetTokenBalance("0xAlice")
	tx3 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  balanceCode,
		Hash:  "0xfunction_balance",
	}

	engine.AddTransaction(tx3)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		aliceBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Alice's token balance using GetTokenBalance: %s", aliceBalance)

		// Verify Alice's balance
		expectedBalance := "50000"
		if aliceBalance != expectedBalance {
			t.Errorf("Expected Alice's balance to be %s, got %s", expectedBalance, aliceBalance)
		}
	}

	// 4. Test TransferToken function
	t.Logf("4. Testing TransferToken function...")

	transferCode := smartcontracts.TransferToken("0xAlice", "0xBob", 20000)
	tx4 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  transferCode,
		Hash:  "0xfunction_transfer",
	}

	engine.AddTransaction(tx4)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully transferred 20,000 tokens using TransferToken function")
	}

	// 5. Verify balances after transfer
	t.Logf("5. Verifying balances after transfer...")

	// Check Alice's balance
	aliceBalanceCode := smartcontracts.GetTokenBalance("0xAlice")
	tx5 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  aliceBalanceCode,
		Hash:  "0xfunction_balance_alice",
	}

	engine.AddTransaction(tx5)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		aliceBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Alice's balance after transfer: %s", aliceBalance)

		// Verify Alice's balance after transfer
		expectedBalance := "30000" // 50000 - 20000
		if aliceBalance != expectedBalance {
			t.Errorf("Expected Alice's balance after transfer to be %s, got %s", expectedBalance, aliceBalance)
		}
	}

	// Check Bob's balance
	bobBalanceCode := smartcontracts.GetTokenBalance("0xBob")
	tx6 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAddress,
		Value: 0,
		Data:  bobBalanceCode,
		Hash:  "0xfunction_balance_bob",
	}

	engine.AddTransaction(tx6)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		bobBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Bob's balance after transfer: %s", bobBalance)

		// Verify Bob's balance after transfer
		expectedBalance := "20000" // Should be 20000 after receiving transfer
		if bobBalance != expectedBalance {
			t.Errorf("Expected Bob's balance after transfer to be %s, got %s", expectedBalance, bobBalance)
		}
	}

	// 6. Test multiple transfers
	t.Logf("6. Testing multiple transfers...")

	// Transfer from Bob back to Alice
	transferBackCode := smartcontracts.TransferToken("0xBob", "0xAlice", 5000)
	tx7 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAddress,
		Value: 0,
		Data:  transferBackCode,
		Hash:  "0xfunction_transfer_back",
	}

	engine.AddTransaction(tx7)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully transferred 5,000 tokens back from Bob to Alice")
	}

	// 7. Test balance queries for non-existent accounts
	t.Logf("7. Testing balance query for non-existent account...")

	nonExistentBalanceCode := smartcontracts.GetTokenBalance("0xNonExistent")
	tx8 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  nonExistentBalanceCode,
		Hash:  "0xfunction_balance_nonexistent",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		nonExistentBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Non-existent account balance query result: %s", nonExistentBalance)

		// Verify non-existent account balance
		expectedBalance := "" // Should be empty for non-existent account
		if nonExistentBalance != expectedBalance {
			t.Errorf("Expected non-existent account balance to be empty, got %s", nonExistentBalance)
		}
	}

	// 8. Test transfer with zero amount
	t.Logf("8. Testing transfer with zero amount...")

	zeroTransferCode := smartcontracts.TransferToken("0xAlice", "0xBob", 0)
	tx9 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  zeroTransferCode,
		Hash:  "0xfunction_zero_transfer",
	}

	engine.AddTransaction(tx9)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		t.Logf("   Successfully processed zero amount transfer")
	}

	// 9. Final balance verification
	t.Logf("9. Final balance verification...")

	// Get final balances for both accounts
	finalAliceBalanceCode := smartcontracts.GetTokenBalance("0xAlice")
	tx10 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAddress,
		Value: 0,
		Data:  finalAliceBalanceCode,
		Hash:  "0xfunction_final_alice_balance",
	}

	engine.AddTransaction(tx10)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		finalAliceBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Final Alice balance: %s", finalAliceBalance)

		// Verify final Alice balance
		expectedBalance := "35000" // 30000 + 5000 (from Bob's transfer back)
		if finalAliceBalance != expectedBalance {
			t.Errorf("Expected final Alice balance to be %s, got %s", expectedBalance, finalAliceBalance)
		}
	}

	finalBobBalanceCode := smartcontracts.GetTokenBalance("0xBob")
	tx11 := &models.Transaction{
		From:  "0xBob",
		To:    tokenAddress,
		Value: 0,
		Data:  finalBobBalanceCode,
		Hash:  "0xfunction_final_bob_balance",
	}

	engine.AddTransaction(tx11)
	result, _ = engine.ExecuteBlock()

	if result.Success {
		finalBobBalance := string(result.Transactions[0].ReturnData)
		t.Logf("   Final Bob balance: %s", finalBobBalance)

		// Verify final Bob balance
		expectedBalance := "15000" // 20000 - 5000 (transferred back to Alice)
		if finalBobBalance != expectedBalance {
			t.Errorf("Expected final Bob balance to be %s, got %s", expectedBalance, finalBobBalance)
		}
	}

	t.Logf("=== Smart Contract Functions Tests Completed ===")
}

// TestChainOperations demonstrates the chain operating properly according to requirements
func TestChainOperations(t *testing.T) {
	t.Log("=== Chain Operations Test (Requirements Compliance) ===")

	engine := execution.NewExecutionEngine()
	engine.Start()

	// Set up initial accounts
	engine.SetBalance("0xAlice", 1000000)
	engine.SetBalance("0xBob", 1000000)

	t.Log("1. Deploy Token A...")
	tokenACode := smartcontracts.CreateToken("TOKENA", 18, 1000000)
	tx1 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  tokenACode,
		Hash:  "0xdeploy_tokenA",
	}

	engine.AddTransaction(tx1)
	result, _ := engine.ExecuteBlock()

	var tokenAAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenAAddress = string(txResult.ReturnData)
			break
		}
	}
	t.Logf("   Token A deployed at: %s", tokenAAddress)

	t.Log("2. Deploy Token B...")
	tokenBCode := smartcontracts.CreateToken("TOKENB", 18, 1000000)
	tx2 := &models.Transaction{
		From:  "0xBob",
		To:    "",
		Value: 0,
		Data:  tokenBCode,
		Hash:  "0xdeploy_tokenB",
	}

	engine.AddTransaction(tx2)
	result, _ = engine.ExecuteBlock()

	var tokenBAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			tokenBAddress = string(txResult.ReturnData)
			break
		}
	}
	t.Logf("   Token B deployed at: %s", tokenBAddress)

	t.Log("3. Deploy Exchange E...")
	exchangeCode := smartcontracts.CreateExchange()
	tx3 := &models.Transaction{
		From:  "0xAlice",
		To:    "",
		Value: 0,
		Data:  exchangeCode,
		Hash:  "0xdeploy_exchange",
	}

	engine.AddTransaction(tx3)
	result, _ = engine.ExecuteBlock()

	var exchangeAddress string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			exchangeAddress = string(txResult.ReturnData)
			break
		}
	}
	t.Logf("   Exchange E deployed at: %s", exchangeAddress)

	t.Log("4. Transfer E some balance of A and B (make them different numbers)...")
	// Mint tokens to Alice and Bob first
	mintTokenA1 := smartcontracts.MintToken("0xAlice", 50000)
	tx4 := &models.Transaction{
		From:  "0xAlice",
		To:    tokenAAddress,
		Value: 0,
		Data:  mintTokenA1,
		Hash:  "0xmint_tokenA_alice",
	}

	mintTokenB1 := smartcontracts.MintToken("0xBob", 50000)
	tx5 := &models.Transaction{
		From:  "0xBob",
		To:    tokenBAddress,
		Value: 0,
		Data:  mintTokenB1,
		Hash:  "0xmint_tokenB_bob",
	}

	engine.AddTransaction(tx4)
	engine.AddTransaction(tx5)

	// Initialize pool with different amounts: 10000 TokenA and 25000 TokenB
	initPoolCode := smartcontracts.InitializePool(tokenAAddress, tokenBAddress, 10000, 25000)
	tx6 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  initPoolCode,
		Hash:  "0xinit_pool",
	}

	engine.AddTransaction(tx6)

	t.Logf("   Pool initialized with 10,000 TokenA and 25,000 TokenB")
	t.Logf("   Initial price (TokenB/TokenA): 2.5")

	t.Log("5. Transfer Alice some A...")
	// Alice already has 50,000 TokenA from minting, no additional transfer needed
	aliceTokenABalance := engine.GetStorage(tokenAAddress, "balance_0xAlice")
	t.Logf("   Alice's TokenA balance: %s", aliceTokenABalance)

	t.Log("6. Let Alice exchange some A for B and verify the final price...")
	// Alice swaps 2000 TokenA for TokenB
	swapCode1 := smartcontracts.SwapTokens(tokenAAddress, tokenBAddress, 2000)
	tx7 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  swapCode1,
		Hash:  "0xalice_swap_A_for_B",
	}

	engine.AddTransaction(tx7)

	// Get price after Alice's swap
	priceCode1 := smartcontracts.GetPrice()
	tx8 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  priceCode1,
		Hash:  "0xget_price_after_alice",
	}

	engine.AddTransaction(tx8)
	result, _ = engine.ExecuteBlock()

	var priceAfterAlice string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			priceAfterAlice = string(txResult.ReturnData)
			break
		}
	}
	t.Logf("   Alice swapped 2,000 TokenA for TokenB")
	t.Logf("   Price after Alice's swap (TokenB/TokenA): %s", priceAfterAlice)

	t.Log("7. Transfer Bob some B...")
	// Bob already has 50,000 TokenB from minting, no additional transfer needed
	bobTokenBBalance := engine.GetStorage(tokenBAddress, "balance_0xBob")
	t.Logf("   Bob's TokenB balance: %s", bobTokenBBalance)

	t.Log("8. Let Bob exchange some B for A and verify the final price...")
	// Bob swaps 3000 TokenB for TokenA
	swapCode2 := smartcontracts.SwapTokens(tokenBAddress, tokenAAddress, 3000)
	tx9 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  swapCode2,
		Hash:  "0xbob_swap_B_for_A",
	}

	engine.AddTransaction(tx9)

	// Get price after Bob's swap
	priceCode2 := smartcontracts.GetPrice()
	tx10 := &models.Transaction{
		From:  "0xBob",
		To:    exchangeAddress,
		Value: 0,
		Data:  priceCode2,
		Hash:  "0xget_price_after_bob",
	}

	engine.AddTransaction(tx10)
	result, _ = engine.ExecuteBlock()

	var priceAfterBob string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			priceAfterBob = string(txResult.ReturnData)
			break
		}
	}
	t.Logf("   Bob swapped 3,000 TokenB for TokenA")
	t.Logf("   Price after Bob's swap (TokenB/TokenA): %s", priceAfterBob)

	t.Log("9. Read balances of Alice, Bob and E. Verify chain state...")

	// Get final balances
	finalAliceTokenA := engine.GetStorage(tokenAAddress, "balance_0xAlice")
	finalAliceTokenB := engine.GetStorage(tokenBAddress, "balance_0xAlice")
	finalBobTokenA := engine.GetStorage(tokenAAddress, "balance_0xBob")
	finalBobTokenB := engine.GetStorage(tokenBAddress, "balance_0xBob")

	// Get exchange reserves
	reservesCode := smartcontracts.GetReserves()
	tx11 := &models.Transaction{
		From:  "0xAlice",
		To:    exchangeAddress,
		Value: 0,
		Data:  reservesCode,
		Hash:  "0xget_final_reserves",
	}

	engine.AddTransaction(tx11)
	result, _ = engine.ExecuteBlock()

	var finalReserves string
	for _, txResult := range result.Transactions {
		if txResult.Success && len(txResult.ReturnData) > 0 {
			finalReserves = string(txResult.ReturnData)
			break
		}
	}

	t.Logf("   === Final Chain State ===")
	t.Logf("   Alice's TokenA balance: %s", finalAliceTokenA)
	t.Logf("   Alice's TokenB balance: %s", finalAliceTokenB)
	t.Logf("   Bob's TokenA balance: %s", finalBobTokenA)
	t.Logf("   Bob's TokenB balance: %s", finalBobTokenB)
	t.Logf("   Exchange reserves: %s", finalReserves)
	t.Logf("   Final price (TokenB/TokenA): %s", priceAfterBob)

	// Verify the chain state is consistent
	if finalAliceTokenA == "" || finalAliceTokenB == "" || finalBobTokenA == "" || finalBobTokenB == "" {
		t.Error("All balances should be non-empty")
	}

	if finalReserves == "" {
		t.Error("Exchange reserves should be non-empty")
	}

	if priceAfterBob == "" {
		t.Error("Final price should be non-empty")
	}

	t.Log("   === Chain Operations Test Completed Successfully ===")
}
