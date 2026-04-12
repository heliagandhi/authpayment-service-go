Hi, saya Helia! <img src="https://media.giphy.com/media/mGcNjsfWAjY5AEZNw6/giphy.gif" width="50">

---

# Auth Payment Service API

Auth Payment Service adalah REST API berbasis Golang yang digunakan untuk mensimulasikan sistem pembayaran, termasuk autentikasi pengguna, merchant linkage, top-up saldo, transaksi pembayaran, refund, dan void transaksi.

Project ini dibuat menggunakan:

- Golang
- Gin Framework
- PostgreSQL
- JWT Authentication
- SQL Transaction Handling

---

# 📌 Fitur Utama

## Authentication

- Register Consumer
- Login Consumer (JWT Token)
- Logout Consumer

## Merchant

- Create Merchant
- Get All Merchant
- Suspend Merchant

## Linkage

- Link Consumer ke Merchant

## Wallet

- Top-Up Balance
- Check Balance
- Transaction History

## Transaction

- Initiate Transaction (Auth Payment)
- Capture Transaction
- Refund Transaction (Partial / Full)
- Void Transaction
- Inquiry Transaction

---

# 📦 Teknologi yang Digunakan

- Golang
- Gin Web Framework
- PostgreSQL
- JWT (github.com/golang-jwt/jwt/v5)
- Bcrypt (password hashing)

---

# 📂 Struktur Project

```

authpayment-service-go/
│
├── config/
│   └── database.go
│
├── controllers/
│
├── docs/
│
├── middleware/
│
├── models/
│
├── repositories/
│
├── request/
│
├── response/
│
├── routes/
│
├── services/
│
├── utils/
│
├── main.go
│
└── README.md

```

---

# ⚙️ Cara Menjalankan Project

## 1 — Clone Repository

```bash
git clone https://github.com/heliagandhi/authpayment-service-go.git

cd authpayment-service-go
```

---

## 2 — Install Dependency

```bash
go mod tidy
```

---

## 3 — Setup Database PostgreSQL

Buat database:

```sql
CREATE DATABASE authpayment;
```

Edit connection string di:

```go
config/database.go
```

Default:

```go
host=localhost
port=5432
user=postgres
password=password
dbname=authpayment
sslmode=disable
```

---

## 4 — Setup Environment Variable

Buat file:

```
.env
```

Isi:

```
JWT_SECRET=supersecretkey123
```

---

## 5 — Jalankan Project

```bash
go run main.go
```

Server akan berjalan di:

```
http://localhost:8080
```

---

# 🔐 Authentication Flow

1. Register user
2. Login → mendapatkan JWT token
3. Gunakan token di header:

```
Authorization: Bearer <token>
```

---

# 📌 API Endpoint List

Base URL:

```
/api/v1
```

---

# 🔐 AUTH MODULE

## Register

```
POST /api/v1/auth/register
```

Request:

```json
{
  "name": "Helia Gandhi",
  "username": "helia",
  "password": "admin1",
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "data": {
    "username": "helia"
  },
  "message": "Consumer Registered Successfully",
  "status": "200"
}
```

---

## Login

```
POST /api/v1/auth/login
```

Request:

```json
{
  "username": "helia",
  "password": "admin1"
}
```

Response:

```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb25zdW1lcl9pZCI6MSwiZXhwIjoxNzc1OTc5MDg0fQ.55wx1KXP5QzJB14p-AevCrASiYqMo9fgBYXBQf4V1C8",
    "token_type": "Bearer",
    "expired_at": "2026-04-12T14:31:24+07:00"
  },
  "message": "Login Successfully",
  "status": "200"
}
```

---

## Logout

```
POST /api/v1/auth/logout
```

Header:

```
Authorization: Bearer <token>
```

Response:

```json
{
  "data": "",
  "message": "Logout Successfully",
  "status": "200"
}
```

---

# 🏪 MERCHANT MODULE

## Create Merchant

```
POST /api/v1/merchants
```

Header:

```
Authorization: Bearer <token>
```

Request:

```json
{
  "name": "BLIBLI",
  "merchant_code": "M0002"
}
```

Response:

```json
{
  "data": {
    "id": 1,
    "name": "BLIBLI",
    "merchant_code": "M0002",
    "status": "ACTIVE"
  },
  "message": "Merchant Created Successfully",
  "status": "200"
}
```

---

## Get All Merchant

```
GET /api/v1/merchants
```

Header:

```
Authorization: Bearer <token>
```

Response:

```json
{
  "data": [
    {
      "id": 2,
      "name": "SHOPEE",
      "merchant_code": "M0001",
      "status": "ACTIVE"
    },
    {
      "id": 1,
      "name": "BLIBLI",
      "merchant_code": "M0002",
      "status": "ACTIVE"
    }
  ],
  "message": "Successfully",
  "status": "200"
}
```

---

## Suspend Merchant

```
PATCH /api/v1/merchant/{id}/suspend
```

Response:

```json
{
  "data": "",
  "message": "Merchant Suspended",
  "status": "200"
}
```

---

# 🔗 LINKAGE MODULE

## Link Merchant

```
POST /api/v1/linkage
```

Request:

```json
{
  "merchant_code": "M0001"
}
```

Response:

```json
{
  "data": {
    "merchant_code": "M0001",
    "status": "LINKED"
  },
  "message": "Merchant Linked Successfully",
  "status": "200"
}
```

---

# 💰 WALLET MODULE

## Transfer-In (Top-Up Balance)

```
POST /api/v1/tranfers-in
```

Request:

```json
{
  "amount": 50000,
  "phone_number": "085100000001"
}
```

Request:

```json
{
  "data": {
    "amount": 50000,
    "status": "SUCCESS"
  },
  "message": "Tranfers In Successfully",
  "status": "200"
}
```

---

## Check Balance

```
POST /api/v1/balance
```

Request:

```json
{
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "data": {
    "name": "Helia Gandhi",
    "phone_number": "085100000001",
    "balance": 100000
  },
  "message": "Balance Retrieved Successfully",
  "status": "200"
}
```

---

## Transaction History

```
POST /api/v1/history
```

Request:

```json
{
  "phone_number": "085100000001",
  "start_date": "2026-04-01",
  "end_date": "2026-04-30"
}
```

Response:

```json
{
  "data": {
    "phone_number": "085100000001",
    "history_transaction": [
      {
        "reference_no": "REF0001",
        "type": "CREDIT",
        "amount": 5000,
        "created_at": "2026-04-12 15:01:32"
      },
      {
        "reference_no": "REF0001",
        "type": "DEBIT",
        "amount": 10000,
        "created_at": "2026-04-12 15:00:33"
      },
      {
        "reference_no": "TOPUP",
        "type": "CREDIT",
        "amount": 50000,
        "created_at": "2026-04-12 14:48:59"
      }
    ]
  },
  "message": "History Retrieved Successfully",
  "status": "200"
}
```

---

# 💳 TRANSACTION MODULE

## Initiate Transaction

```
POST /api/v1/transactions
```

Request:

```json
{
  "reference_no": "REF0001",
  "merchant_code": "M0002",
  "amount": 10000,
  "phone_number": "085100000001"
}
```

Request:

```json
{
  "data": {
    "reference_no": "REF0001",
    "status": "INITIATED",
    "amount": 10000,
    "phone_number": "085100000001",
    "created_at": "2026-04-12T14:57:19.474725+07:00",
    "expired_at": "2026-04-12T15:12:19.4743771+07:00"
  },
  "message": "Transaction Initiated Successfully",
  "status": "200"
}
```

---

## Capture Transaction

```
POST /api/v1/transactions/capture
```

Request:

```json
{
  "reference_no": "REF0001",
  "merchant_code": "M0002",
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "data": {
    "reference_no": "REF0001",
    "status": "CAPTURED",
    "amount": 10000,
    "phone_number": "085100000001",
    "created_at": "2026-04-12T14:57:19.474725+07:00",
    "captured_at": "2026-04-12T15:00:33.984732+07:00"
  },
  "message": "Transaction Captured Successfully",
  "status": "200"
}
```

---

## Refund Transaction

```
POST /api/v1/transactions/refund
```

Request:

```json
{
  "reference_no": "REF0001",
  "merchant_code": "M0002",
  "phone_number": "085100000001",
  "amount": 5000
}
```

Response:

```json
{
  "data": {
    "reference_no": "REF0001",
    "status": "RESERVE_REFUND",
    "amount": 10000,
    "refunded_amount": 5000,
    "phone_number": "085100000001",
    "created_at": "2026-04-12T14:57:19.474725+07:00",
    "captured_at": "2026-04-12T15:00:33.984732+07:00",
    "refunded_at": "2026-04-12T15:01:32.033367+07:00"
  },
  "message": "Transaction Refunded Successfully",
  "status": "200"
}
```

---

## Void Transaction

```
POST /api/v1/transactions/void
```

Request:

```json
{
  "reference_no": "REF001",
  "merchant_code": "M0001",
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "data": {
    "reference_no": "REF0002",
    "status": "VOID",
    "amount": 10000,
    "phone_number": "085100000001",
    "void_at": "2026-04-12T15:02:20.048673+07:00"
  },
  "message": "Transaction Voided Successfully",
  "status": "200"
}
```

---

## Inquiry Transaction

```
POST /api/v1/transactions/inquiry
```

Request:

```json
{
  "reference_no": "REF0002",
  "merchant_code": "M0002",
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "data": {
    "reference_no": "REF0002",
    "status": "VOID",
    "amount": 10000,
    "phone_number": "085100000001",
    "created_at": "2026-04-12T15:02:10.535825+07:00",
    "voided_at": "2026-04-12T15:02:20.048673+07:00"
  },
  "message": "Transaction Inquiry Successfully",
  "status": "200"
}
```

---

# 📊 Business Flow

## Payment Flow

```
Authpayment(Initiated) → Capture → Refund
           ↓
          Void
```

---

# 🧠 Business Rules

## Transaction Expiry

- Transaction INITIATED hanya valid selama **15 menit**
- Jika expired → tidak bisa capture

---

## Refund Rules

- Refund hanya bisa dilakukan jika status **CAPTURED**
- Refund tidak boleh melebihi amount
- Partial refund diperbolehkan
- Full refund → status menjadi **REFUNDED**

---

## Void Rules

- Void hanya bisa dilakukan jika status **INITIATED**

---

# 🧪 Testing

Gunakan:

- Postman
- curl
- Swagger ([Swagger Authpayment Transaction](http://localhost:8080/swagger/index.html))

Pastikan selalu menyertakan:

```
Authorization: Bearer <token>
```

---

# 🚀 Deployment (Railway)

Langkah umum:

1. Push project ke GitHub
2. Create Railway Project
3. Connect PostgreSQL
4. Set Environment Variable:

```
DATABASE_URL
JWT_SECRET
PORT
```

5. Deploy

---
