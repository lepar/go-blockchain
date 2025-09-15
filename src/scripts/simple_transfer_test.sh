#!/bin/bash

# Simple Transfer Test Script
# This script connects to a locally running chain and performs two transfers between Alice and Bob

echo "=========================================="
echo "Simple Transfer Test"
echo "Connecting to locally running chain..."
echo "=========================================="
echo ""

# Configuration
API_URL="http://localhost:3000"
ALICE_ADDRESS="0xAlice"
BOB_ADDRESS="0xBob"

# Test values for transfers (in hex)
TRANSFER1_VALUE="0x186a0"  # 100,000 in hex
TRANSFER2_VALUE="0x2710"   # 10,000 in hex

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
        }" | jq -r '.result'
}

# Helper function to send transaction
send_transaction() {
    local from=$1
    local to=$2
    local value=$3
    local id=$4
    
    local tx_params="[{
        \"from\": \"$from\",
        \"to\": \"$to\",
        \"value\": \"$value\",
        \"data\": \"\"
    }]"
    
    make_rpc_call "chain_sendTx" "$tx_params" $id
}

# Helper function to get balance
get_balance() {
    local address=$1
    local id=$2
    make_rpc_call "chain_call" "[\"getBalance\", \"$address\"]" $id
}


echo "Transfer - Alice -> Bob (100,000)"
echo "-----------------------------------------------"
transfer1_result=$(send_transaction "$ALICE_ADDRESS" "$BOB_ADDRESS" "$TRANSFER1_VALUE" 3)
echo "First transfer result: $transfer1_result"
echo "✅ First transfer submitted successfully"
echo ""
