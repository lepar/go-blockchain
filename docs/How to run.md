# How to Run the Blockchain Client

This document provides comprehensive instructions for building, running, and operating the blockchain client.

## Prerequisites

Before running the blockchain client, ensure you have the following installed:

- **Go 1.19 or higher** - Download from [golang.org](https://golang.org/dl/)
- **Git** - For cloning the repository
- **curl** - For testing API endpoints
- **jq** - For JSON processing in test scripts (optional but recommended)

### Verify Go Installation

```bash
go version
```

You should see output similar to: `go version go1.19 linux/amd64`

## Building the Project

### 1. Clone and Navigate to Project

```bash
git clone <repository-url>
cd blockchain-client
```

### 2. Initialize Go Modules

The project uses Go modules. The `go.mod` file is already configured:

```go
module blockchain-client
go 1.19
```

### 3. Download Dependencies

```bash
go mod tidy
```

This will download all required dependencies and create a `go.sum` file.

## Running the Blockchain Client

### Run the Main Blockchain Node

The main blockchain node starts the complete system including:
- Genesis block creation
- Execution engine initialization
- Block mining process
- JSON-RPC API server

```bash
# From the project root directory
go run src/main.go
```

**Expected Output:**
```
Creating Genesis Block...
   Genesis block created with hash: 0x1234...
Initializing Execution Engine...
Starting API Server...
   [API] JSON-RPC Server starting on port 3000
```

### Transaction Flow

1. **Transaction Submission**: Client submits transaction via JSON-RPC
2. **Pending Queue**: Transaction added to miner's pending queue
3. **Block Mining**: Miner creates new block with pending transactions
4. **Execution**: Execution engine processes transactions in block
5. **State Update**: Global state updated with transaction results
6. **Block Addition**: New block added to blockchain



## Configuration

### Port Configuration

The API server runs on port 3000 by default. To change this, modify the port parameter in `main.go`:

```go
apiServer := api.NewAPI(executionEngine, "8080", miner) // Change to port 8080
```

### Mining Interval

The block mining interval is set to 5 seconds. To modify this, change the ticker duration in `main.go`:

```go
ticker := time.NewTicker(10 * time.Second) // Change to 10 seconds
```

### Initial Balances

Initial account balances can be set in the execution engine. See `test_execution.go` for examples:

```go
engine.SetBalance("0xAlice", 1000000)
engine.SetBalance("0xBob", 500000)
```

## Troubleshooting

### Common Issues

1. **Port Already in Use**
   ```
   Error: listen tcp :3000: bind: address already in use
   ```
   **Solution**: Kill the existing process or change the port

2. **Go Module Issues**
   ```
   Error: cannot find module
   ```
   **Solution**: Run `go mod tidy` to download dependencies

3. **Permission Denied on Scripts**
   ```
   Error: Permission denied
   ```
   **Solution**: Make scripts executable with `chmod +x src/scripts/*.sh`



## API Reference

### JSON-RPC Methods

The API implements the following JSON-RPC methods:

- `chain_sendTx` - Submit a new transaction
- `chain_getBlock` - Get block information
- `chain_getLatestBlock` - Get latest block
- `chain_call` - Call contract function

### Request Format

All requests should be POST requests to `http://localhost:3000/` with JSON-RPC 2.0 format:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "chain_sendTx",
  "params": [...]
}
```

## Next Steps

After successfully running the blockchain client, you can:

1. Explore the smart contract examples in `src/smart-contracts/`
2. Implement custom smart contracts using the instruction set
3. Extend the virtual machine with additional operations
4. Add persistence layer for blockchain data
5. Implement consensus mechanisms
6. Add networking capabilities for multi-node operation
