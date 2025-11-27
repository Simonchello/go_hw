### 1. Get Balance
```bash
GET /balance/{userId}
```
Returns the current balance for a user.

**Example:**
```bash
curl -X GET http://localhost:8082/balance/1
```

**Response:**
```json
{"userId": 1, "amount": 1000}
```

### 2. Deposit Funds
```bash
POST /balance/{userId}/deposit
Content-Type: application/json

{
  "amount": 1000
}
```
Adds funds to a user's balance.

**Example:**
```bash
curl -X POST http://localhost:8082/balance/1/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount": 1000}'
```

**Response:**
```json
{"userId": 1, "amount": 1000}
```

### 3. Transfer Funds
```bash
POST /balance/transfer
Content-Type: application/json

{
  "from": 1,
  "to": 2,
  "amount": 300
}
```
Transfers funds from one user to another.

**Example:**
```bash
curl -X POST http://localhost:8082/balance/transfer \
  -H "Content-Type: application/json" \
  -d '{"from": 1, "to": 2, "amount": 300}'
```

**Response:**
```json
{"status": "success"}
```

## Rules
- Balance cannot go negative
- Cannot transfer to yourself
- Amount must be positive
- Initial balance is 0 for new users


### Requirements
- Go 1.21 or higher

### Start the service
```bash
cd /PATH/hw3
go run main.go
```

The service will start on port 8082.

## Running with Docker

### Start via docker
```bash
cd /PATH/hw3
docker-compose up --build
```

### Stop
```bash
docker-compose down
```

## Author
Simon Primak
