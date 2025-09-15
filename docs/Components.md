## Architecture Overview

### 1. State Management (`execution/state.go`)
- **Global State**: Manages account balances, contract storage, and contract code
- **Account Management**: Handles both EOA (Externally Owned Accounts) and contract accounts
- **Storage System**: Key-value storage for smart contracts
- **Snapshot/Revert**: Supports state rollback for failed transactions

### 2. Virtual Machine (`execution/vm.go`)
- **Transaction Execution**: Processes different types of transactions (transfers, contract calls, contract creation)
- **Contract Logic**: Executes smart contract bytecode using a simple instruction set
- **Call Frames**: Manages function call contexts and return values

### 3. Execution Engine (`execution/engine.go`)
- **Transaction Pool**: Manages pending transactions
- **Block Execution**: Coordinates transaction execution and state transitions
- **Validation**: Validates transactions before execution
- **Error Handling**: Provides rollback mechanisms for failed executions

### 4. API Server (`api/api.go`)
- **RESTful Endpoints**: Provides HTTP API for blockchain interaction
- **Transaction Submission**: Accepts and validates new transactions
- **State Queries**: Allows querying account balances and contract storage
- **Contract Management**: Supports contract deployment and interaction

## Key Features

### Smart Contract Support
- **Contract Deployment**: Deploy new smart contracts with custom bytecode
- **Contract Calls**: Execute contract functions with parameters
- **Storage Management**: Persistent storage for contract state
- **Token Operations**: Built-in support for token transfers, minting, and burning

### State Management
- **Atomic Transactions**: All-or-nothing transaction execution
- **State Snapshots**: Rollback capability for failed transactions
- **Concurrent Access**: Thread-safe state operations
- **Account Creation**: Automatic account creation for new addresses
