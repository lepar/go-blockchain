# Blockchain Client

A simple blockchain client demonstrating block production and smart contract execution

## Blocks and State
### The blockchain is a linked list

**Implementation**: The blockchain uses a singly linked list structure where each block contains a `PrevHash` field that links to the previous block. Blocks are stored in a slice (`[]models.Block`) with sequential integer IDs (block numbers) that serve as array indices.

**Code Location**: 
- `src/models/block_model.go` - Block structure with Header containing PrevHash
- `src/main.go` - Blockchain struct with Blocks slice
- `src/block/block.go` - Block generation with hash linking

### Each block contains a single transaction and the copy of the final state of all deployed smart contracts. Applying the latest tx to the previous block state results in the latest block.

**Implementation**: Each block contains exactly one transaction (enforced in `mineBlock()` function). The execution engine maintains the global state and applies transactions sequentially. After each transaction execution, the state is updated with the new balances, contract storage, and deployed contracts.

**Code Location**:
- `src/main.go` - BlockMiner.mineBlock() processes one transaction per block
- `src/execution/engine.go` - ExecuteBlock() applies transactions to state
- `src/execution/state.go` - State management for accounts and contract storage

### Graceful handling of panics caused by simulation reverts.

**Implementation**: The execution engine includes panic handling and state rollback mechanisms. When a transaction fails, the system:
1. Catches execution errors in the VM
2. Rolls back state changes using `state.RevertToSnapshot()`
3. Returns detailed error information without crashing
4. Continues processing subsequent transactions

**Code Location**:
- `src/execution/engine.go` - ExecuteBlock() with state snapshot and rollback
- `src/execution/vm.go` - VM execution with error handling
- `src/execution/state.go` - Snapshot and revert functionality


## RPC API

### chain_getLatestBlock: returns the full block

**Implementation**: The API implements `chain_getLatestBlock` method that returns the complete block information including header (number, hash, prevHash, timestamp) and body (transactions).

**Code Location**: `src/api/rpc_endpoint.go` - handleChainGetLatestBlock()

### chain_getBlockByNumber: returns the full block with block number

**Implementation**: The API implements `chain_getBlockByNumber` method that accepts a block number (hex or decimal) and returns the full block information. Supports special values like "latest".

**Code Location**: `src/api/rpc_endpoint.go` - handleChainGetBlockByNumber()

### chain_sendTx: includes the tx on top of the chain and returns the latest state

**Implementation**: The API implements `chain_sendTx` method that:
1. Accepts transaction parameters (from, to, value, data)
2. Adds the transaction to the miner's pending queue
3. Triggers immediate mining
4. Returns both transaction hash and the latest state

**Code Location**: `src/api/rpc_endpoint.go` - handleChainSendTx()

### chain_call: takes a function name and arguments, simulates and returns the return value

**Implementation**: The API implements `chain_call` method that simulates smart contract function calls without modifying state. It executes the call and returns the result value.

**Code Location**: `src/api/rpc_endpoint.go` - handleChainCall()

## Block builder: Async block builder goroutine that takes transactions from the RPC requests and creates new blocks, every 5 seconds

**Implementation**: The BlockMiner runs as an async goroutine that:
1. Uses a ticker to create blocks every 5 seconds (`time.NewTicker(5 * time.Second)`)
2. Takes transactions from the pending queue (one per block)
3. Processes transactions through the execution engine
4. Creates new blocks and adds them to the blockchain
5. Supports immediate mining triggers via channels

**Code Location**: `src/main.go` - BlockMiner.Start() and mineBlock()

## Testing

Comprehensive test suite covering:
- Execution engine functionality
- Token contract operations
- Exchange contract operations
- Edge cases and error conditions
- Integration testing of the components
- Chain operations demonstration


### src/execution/execution_test.go
This unit test demonstrates the entire flow by mocking the execution using the execution engine

To run:
go test -v src/execution/execution_test.go

## Smart Contract Logic in the VM

### Token Smart Contract
- **Create**: Deploy new token contracts with symbol, decimals, and total supply
- **Transfer**: Transfer tokens between accounts
- **Mint**: Mint new tokens to specified addresses
- **Burn**: Burn tokens from accounts
- **GetBalance**: Query token balances

### Exchange Smart Contract
- **Create Pool**: Initialize liquidity pools between two tokens
- **Add Liquidity**: Add tokens to existing pools
- **Swap**: Execute token swaps using constant product formula
- **Get Price**: Calculate current token prices
- **Get Reserves**: Query pool reserve amounts

