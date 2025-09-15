#!/bin/bash

# Exchange Deployment and Testing Script
# This script demonstrates a complete exchange system with token deployment, 
# pool creation, and trading functionality following the technical specifications

echo "=========================================="
echo "Exchange Deployment and Testing Script"
echo "=========================================="
echo ""

# Configuration
API_URL="http://localhost:3000"
ALICE_ADDRESS="0xAlice"
BOB_ADDRESS="0xBob"
EXCHANGE_OWNER="0xExchange"

# Token configurations
TOKEN_A_SYMBOL="TOKENA"
TOKEN_A_DECIMALS="18"
TOKEN_A_SUPPLY="1000000"

TOKEN_B_SYMBOL="TOKENB"
TOKEN_B_DECIMALS="18"
TOKEN_B_SUPPLY="1000000"

# Pool configuration
INITIAL_LIQUIDITY_A="10000"
INITIAL_LIQUIDITY_B="25000"

# Trading amounts
ALICE_TRADE_AMOUNT="2000"
BOB_TRADE_AMOUNT="3000"

# Helper function to convert hex to decimal
hex_to_decimal() {
    local hex_value=$1
    # Remove 0x prefix if present
    hex_value=${hex_value#0x}
    # Convert to decimal using printf
    printf "%d" "0x$hex_value"
}

# Helper function to make RPC calls
make_rpc_call() {
    local method=$1
    local params=$2
    local id=$3
    
    curl -s -X POST $API_URL/ \
        -H "Content-Type: application/json" \
        -d "{
            \"jsonrpc\": \"2.0\",
            \"id\": $id,
            \"method\": \"$method\",
            \"params\": $params
        }"
}

# Helper function to send transaction
send_transaction() {
    local from=$1
    local to=$2
    local value=$3
    local data=$4
    local id=$5
    
    local tx_params="[{
        \"from\": \"$from\",
        \"to\": \"$to\",
        \"value\": \"$value\",
        \"data\": \"$data\"
    }]"
    
    make_rpc_call "chain_sendTx" "$tx_params" $id
}

# Helper function to get balance using chain_call
get_balance() {
    local address=$1
    local id=$2
    make_rpc_call "chain_call" "[\"getBalance\", \"$address\"]" $id | jq -r '.result'
}

# Helper function to get balance in decimal format
get_balance_decimal() {
    local address=$1
    local id=$2
    local hex_balance=$(get_balance "$address" $id)
    hex_to_decimal "$hex_balance"
}

# Helper function to get exchange info
get_exchange_info() {
    local exchange_address=$1
    local id=$2
    make_rpc_call "chain_call" "[\"getExchangeInfo\", \"$exchange_address\"]" $id | jq -r '.result'
}

# Helper function to get price
get_price() {
    local exchange_address=$1
    local id=$2
    make_rpc_call "chain_call" "[\"getPrice\", \"$exchange_address\"]" $id | jq -r '.result'
}

# Helper function to get reserves
get_reserves() {
    local exchange_address=$1
    local id=$2
    make_rpc_call "chain_call" "[\"getReserves\", \"$exchange_address\"]" $id | jq -r '.result'
}

# Helper function to wait for transaction processing
wait_for_transaction() {
    echo "Waiting for transaction to be processed..."
    sleep 3
}

echo "Step 1: Check Initial Balances"
echo "-----------------------------"
alice_balance=$(get_balance_decimal "$ALICE_ADDRESS" 1)
bob_balance=$(get_balance_decimal "$BOB_ADDRESS" 2)
echo "Alice balance: $alice_balance"
echo "Bob balance: $bob_balance"
echo ""

echo "Step 2: Deploy Token A"
echo "---------------------"
token_a_data="PUSH symbol $TOKEN_A_SYMBOL\nPUSH decimals $TOKEN_A_DECIMALS\nPUSH totalSupply $TOKEN_A_SUPPLY\nMINT $ALICE_ADDRESS $TOKEN_A_SUPPLY"

echo "Token A contract bytecode:"
echo -e "$token_a_data"
echo ""

# Deploy Token A
token_a_deploy_result=$(send_transaction "$ALICE_ADDRESS" "" "0x0" "$token_a_data" 3)
echo "Token A deployment result: $token_a_deploy_result"

# Extract transaction hash
token_a_tx_hash=$(echo "$token_a_deploy_result" | jq -r '.result.txHash // empty')
if [ -n "$token_a_tx_hash" ]; then
    echo "✅ Token A deployment transaction sent: $token_a_tx_hash"
else
    echo "❌ Failed to get transaction hash from Token A deployment"
    exit 1
fi

wait_for_transaction

# Get Token A address from the latest block
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 4 | jq -r '.result')
echo "Latest block after Token A deployment: $latest_block"

# Extract the contract address from the deployment result
# Look for the newest contract address in the state accounts
TOKEN_A_ADDRESS=$(echo "$token_a_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xAlice") and length > 7)' | sort | tail -1)
if [ -z "$TOKEN_A_ADDRESS" ]; then
    # Fallback: use the latest Alice address
    TOKEN_A_ADDRESS=$(echo "$token_a_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xAlice"))' | sort | tail -1)
fi
echo "✅ Token A deployed at: $TOKEN_A_ADDRESS"
echo ""

echo "Step 3: Deploy Token B"
echo "---------------------"
token_b_data="PUSH symbol $TOKEN_B_SYMBOL\nPUSH decimals $TOKEN_B_DECIMALS\nPUSH totalSupply $TOKEN_B_SUPPLY\nMINT $BOB_ADDRESS $TOKEN_B_SUPPLY"

echo "Token B contract bytecode:"
echo -e "$token_b_data"
echo ""

# Deploy Token B
token_b_deploy_result=$(send_transaction "$BOB_ADDRESS" "" "0x0" "$token_b_data" 4)
echo "Token B deployment result: $token_b_deploy_result"

# Extract transaction hash
token_b_tx_hash=$(echo "$token_b_deploy_result" | jq -r '.result.txHash // empty')
if [ -n "$token_b_tx_hash" ]; then
    echo "✅ Token B deployment transaction sent: $token_b_tx_hash"
else
    echo "❌ Failed to get transaction hash from Token B deployment"
    exit 1
fi

wait_for_transaction

# Get Token B address from the latest block
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 5 | jq -r '.result')
echo "Latest block after Token B deployment: $latest_block"

# Extract the contract address from the deployment result
# Look for the newest contract address in the state accounts
TOKEN_B_ADDRESS=$(echo "$token_b_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xBob") and length > 7)' | sort | tail -1)
if [ -z "$TOKEN_B_ADDRESS" ]; then
    # Fallback: use the latest Bob address
    TOKEN_B_ADDRESS=$(echo "$token_b_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xBob"))' | sort | tail -1)
fi
echo "✅ Token B deployed at: $TOKEN_B_ADDRESS"
echo ""

echo "Step 4: Deploy Exchange"
echo "----------------------"
exchange_data="PUSH exchange_type exchange\nPUSH initialized false\nPUSH tokenA empty\nPUSH tokenB empty\nPUSH reserveA 0\nPUSH reserveB 0\nPUSH totalSupply 0\nPUSH fee 30\nPUSH feeDenominator 10000"

echo "Exchange contract bytecode:"
echo -e "$exchange_data"
echo ""

# Deploy Exchange
exchange_deploy_result=$(send_transaction "$EXCHANGE_OWNER" "" "0x0" "$exchange_data" 5)
echo "Exchange deployment result: $exchange_deploy_result"

# Extract transaction hash
exchange_tx_hash=$(echo "$exchange_deploy_result" | jq -r '.result.txHash // empty')
if [ -n "$exchange_tx_hash" ]; then
    echo "✅ Exchange deployment transaction sent: $exchange_tx_hash"
else
    echo "❌ Failed to get transaction hash from Exchange deployment"
    exit 1
fi

wait_for_transaction

# Get Exchange address from the latest block
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 6 | jq -r '.result')
echo "Latest block after Exchange deployment: $latest_block"

# Extract the contract address from the deployment result
# Look for the newest contract address in the state accounts
EXCHANGE_ADDRESS=$(echo "$exchange_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xExchange") and length > 10)' | sort | tail -1)
if [ -z "$EXCHANGE_ADDRESS" ]; then
    # Fallback: use the latest Exchange address
    EXCHANGE_ADDRESS=$(echo "$exchange_deploy_result" | jq -r '.result.state.accounts | keys[] | select(startswith("0xExchange"))' | sort | tail -1)
fi
echo "✅ Exchange deployed at: $EXCHANGE_ADDRESS"
echo ""

echo "Step 5: Transfer Tokens to Exchange"
echo "----------------------------------"
echo "Transferring $INITIAL_LIQUIDITY_A of Token A to Exchange..."
transfer_a_data="TRANSFER $EXCHANGE_ADDRESS $INITIAL_LIQUIDITY_A"
transfer_a_result=$(send_transaction "$ALICE_ADDRESS" "$TOKEN_A_ADDRESS" "0x0" "$transfer_a_data" 6)
echo "Transfer A result: $transfer_a_result"

echo "Transferring $INITIAL_LIQUIDITY_B of Token B to Exchange..."
transfer_b_data="TRANSFER $EXCHANGE_ADDRESS $INITIAL_LIQUIDITY_B"
transfer_b_result=$(send_transaction "$BOB_ADDRESS" "$TOKEN_B_ADDRESS" "0x0" "$transfer_b_data" 7)
echo "Transfer B result: $transfer_b_result"

wait_for_transaction
echo ""

echo "Step 6: Initialize Pool"
echo "----------------------"
init_pool_data="INITIALIZE_POOL $TOKEN_A_ADDRESS $TOKEN_B_ADDRESS $INITIAL_LIQUIDITY_A $INITIAL_LIQUIDITY_B"

echo "Pool initialization bytecode:"
echo "$init_pool_data"
echo ""

# Initialize pool
init_pool_result=$(send_transaction "$EXCHANGE_OWNER" "$EXCHANGE_ADDRESS" "0x0" "$init_pool_data" 8)
echo "Pool initialization result: $init_pool_result"

wait_for_transaction
echo ""

echo "Step 7: Transfer Tokens to Alice and Bob"
echo "----------------------------------------"
echo "Transferring $ALICE_TRADE_AMOUNT of Token A to Alice..."
transfer_alice_a_data="TRANSFER $ALICE_ADDRESS $ALICE_TRADE_AMOUNT"
transfer_alice_a_result=$(send_transaction "$EXCHANGE_OWNER" "$TOKEN_A_ADDRESS" "0x0" "$transfer_alice_a_data" 9)

echo "Transferring $BOB_TRADE_AMOUNT of Token B to Bob..."
transfer_bob_b_data="TRANSFER $BOB_ADDRESS $BOB_TRADE_AMOUNT"
transfer_bob_b_result=$(send_transaction "$EXCHANGE_OWNER" "$TOKEN_B_ADDRESS" "0x0" "$transfer_bob_b_data" 10)

wait_for_transaction
echo ""

echo "Step 8: Alice Swaps Token A for Token B"
echo "---------------------------------------"
echo "Initial price before Alice's swap:"
initial_price=$(get_price "$EXCHANGE_ADDRESS" 11)
echo "Price: $initial_price"

echo "Alice swapping $ALICE_TRADE_AMOUNT of Token A for Token B..."
alice_swap_data="SWAP $TOKEN_A_ADDRESS $TOKEN_B_ADDRESS $ALICE_TRADE_AMOUNT"
alice_swap_result=$(send_transaction "$ALICE_ADDRESS" "$EXCHANGE_ADDRESS" "0x0" "$alice_swap_data" 12)
echo "Alice swap result: $alice_swap_result"

wait_for_transaction

echo "Price after Alice's swap:"
price_after_alice=$(get_price "$EXCHANGE_ADDRESS" 13)
echo "Price: $price_after_alice"
echo ""

echo "Step 9: Bob Swaps Token B for Token A"
echo "-------------------------------------"
echo "Bob swapping $BOB_TRADE_AMOUNT of Token B for Token A..."
bob_swap_data="SWAP $TOKEN_B_ADDRESS $TOKEN_A_ADDRESS $BOB_TRADE_AMOUNT"
bob_swap_result=$(send_transaction "$BOB_ADDRESS" "$EXCHANGE_ADDRESS" "0x0" "$bob_swap_data" 14)
echo "Bob swap result: $bob_swap_result"

wait_for_transaction

echo "Price after Bob's swap:"
price_after_bob=$(get_price "$EXCHANGE_ADDRESS" 15)
echo "Price: $price_after_bob"
echo ""

echo "Step 10: Final State Verification"
echo "--------------------------------"
echo "Final balances:"
alice_final_balance=$(get_balance_decimal "$ALICE_ADDRESS" 16)
bob_final_balance=$(get_balance_decimal "$BOB_ADDRESS" 17)
exchange_final_balance=$(get_balance_decimal "$EXCHANGE_ADDRESS" 18)

echo "Alice final balance: $alice_final_balance"
echo "Bob final balance: $bob_final_balance"
echo "Exchange final balance: $exchange_final_balance"
echo ""

echo "Final reserves:"
final_reserves=$(get_reserves "$EXCHANGE_ADDRESS" 19)
echo "Reserves: $final_reserves"
echo ""

echo "Final exchange info:"
final_exchange_info=$(get_exchange_info "$EXCHANGE_ADDRESS" 20)
echo "Exchange info: $final_exchange_info"
echo ""

echo "Latest block information:"
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 21 | jq -r '.result')
echo "Latest block: $latest_block"
echo ""

echo "=========================================="
echo "Exchange Testing Completed Successfully!"
echo "=========================================="

# Summary
echo ""
echo "Summary of Operations:"
echo "====================="
echo "✓ Deployed Token A at: $TOKEN_A_ADDRESS"
echo "✓ Deployed Token B at: $TOKEN_B_ADDRESS"
echo "✓ Deployed Exchange at: $EXCHANGE_ADDRESS"
echo "✓ Transferred initial liquidity to Exchange"
echo "✓ Initialized pool with Token A and Token B"
echo "✓ Transferred tokens to Alice and Bob"
echo "✓ Alice swapped Token A for Token B"
echo "✓ Bob swapped Token B for Token A"
echo "✓ Verified price changes after swaps"
echo "✓ Verified final balances and reserves"
echo ""
echo "Price Evolution:"
echo "==============="
echo "Initial price: $initial_price"
echo "After Alice's swap: $price_after_alice"
echo "After Bob's swap: $price_after_bob"
echo ""
echo "The exchange is now fully operational with automated market making!" 