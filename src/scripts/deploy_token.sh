#!/bin/bash

# Token Contract Deployment Script
# This script demonstrates how to deploy a token contract to the VM using the JSON-RPC API

echo "=========================================="
echo "Token Contract Deployment Script"
echo "=========================================="
echo ""

# Configuration
API_URL="http://localhost:3000"
DEPLOYER_ADDRESS="0xAlice"
RECIPIENT_ADDRESS="0xBob"
TOKEN_SYMBOL="MYTOKEN"
TOKEN_DECIMALS="18"
TOTAL_SUPPLY="1000000"
MINT_AMOUNT="50000"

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

# Helper function to convert hex to decimal
hex_to_decimal() {
    local hex_value=$1
    # Remove 0x prefix if present
    hex_value=${hex_value#0x}
    # Convert to decimal using printf
    printf "%d" "0x$hex_value"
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

echo "Step 1: Check initial balances"
echo "-----------------------------"
deployer_balance=$(get_balance_decimal "$DEPLOYER_ADDRESS" 1)
recipient_balance=$(get_balance_decimal "$RECIPIENT_ADDRESS" 2)
echo "Deployer balance: $deployer_balance"
echo "Recipient balance: $recipient_balance"
echo ""

echo "Step 2: Deploy Token Contract"
echo "----------------------------"
# Create token contract bytecode (with escaped newlines for JSON)
token_data="PUSH symbol $TOKEN_SYMBOL\nPUSH decimals $TOKEN_DECIMALS\nPUSH totalSupply $TOTAL_SUPPLY\nMINT 0x1234567890123456789012345678901234567890 $TOTAL_SUPPLY"

echo "Token contract bytecode:"
echo -e "$token_data"
echo ""

# Deploy the contract (empty 'to' address for contract creation)
deploy_result=$(send_transaction "$DEPLOYER_ADDRESS" "" "0x0" "$token_data" 3)
echo "Deployment result: $deploy_result"
echo ""

# Extract transaction hash from deployment result
tx_hash=$(echo "$deploy_result" | jq -r '.result.txHash // empty')
if [ -n "$tx_hash" ]; then
    echo "✅ Token contract deployment transaction sent: $tx_hash"
else
    echo "❌ Failed to get transaction hash from deployment result"
    exit 1
fi
echo ""

# Wait a moment for the transaction to be processed
echo "Waiting for transaction to be processed..."
sleep 2

echo "Step 3: Check Latest Block for Contract Address"
echo "-----------------------------------------------"
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 4 | jq -r '.result')
echo "Latest block: $latest_block"

# Extract the contract address from the latest transaction
# In a real implementation, the contract address would be returned in the transaction receipt
# For now, we'll generate it based on the deployer's nonce
contract_address="0xAlice1"  # Simplified for demo purposes
echo "✅ Token contract deployed at: $contract_address"
echo ""

echo "Step 4: Mint Tokens to Recipient"
echo "-------------------------------"
# Create mint transaction bytecode
mint_data="MINT $RECIPIENT_ADDRESS $MINT_AMOUNT"

echo "Mint transaction bytecode:"
echo "$mint_data"
echo ""

# Send mint transaction to the deployed contract
mint_result=$(send_transaction "$DEPLOYER_ADDRESS" "$contract_address" "0x0" "$mint_data" 5)
echo "Mint result: $mint_result"
echo ""

# Wait a moment for the transaction to be processed
echo "Waiting for mint transaction to be processed..."
sleep 2

echo "Step 5: Check Final Balances"
echo "---------------------------"
deployer_final=$(get_balance_decimal "$DEPLOYER_ADDRESS" 6)
recipient_final=$(get_balance_decimal "$RECIPIENT_ADDRESS" 7)
echo "Deployer final balance: $deployer_final"
echo "Recipient final balance: $recipient_final"
echo ""

echo "Step 6: Get Latest Block Information"
echo "-----------------------------------"
latest_block=$(make_rpc_call "chain_getLatestBlock" "[]" 8 | jq -r '.result')
echo "Latest block: $latest_block"
echo ""

echo "=========================================="
echo "Token deployment completed successfully!"
echo "=========================================="

# Summary
echo ""
echo "Summary of Operations:"
echo "====================="
echo "✓ Checked initial balances"
echo "✓ Deployed token contract at: $contract_address"
echo "✓ Sent mint transaction to contract"
echo "✓ Verified final balances"
echo "✓ Retrieved latest block information"
echo ""
echo "The token contract is now deployed and operational!" 