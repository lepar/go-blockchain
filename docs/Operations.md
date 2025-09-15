
### 1. Health Check

```bash
curl http://localhost:3000/api/health
```

### 2. Get Account Balance

```bash
curl http://localhost:3000/api/state/balance/0xAlice
```

### 3. Send Transaction

```bash
curl -X POST http://localhost:3000/api/transaction/send \
  -H "Content-Type: application/json" \
  -d '{
    "from": "0xAlice",
    "to": "0xBob", 
    "value": 100000,
    "data": ""
  }'
```

### 4. Deploy Smart Contract

```bash
curl -X POST http://localhost:3000/api/contract/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "from": "0xAlice",
    "data": "PUSH name TEST\nPUSH symbol TST\nPUSH decimals 18"
  }'
```

### 5. Run Test Scripts

The project includes several test scripts in `src/scripts/`:

```bash
# Simple transfer test
chmod +x src/scripts/simple_transfer_test.sh
./src/scripts/simple_transfer_test.sh

# Token deployment test
chmod +x src/scripts/deploy_token.sh
./src/scripts/deploy_token.sh

# Exchange contract test
chmod +x src/scripts/deploy_exchange.sh
./src/scripts/deploy_exchange.sh
```
