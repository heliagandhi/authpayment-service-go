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
- Get Profile Consumer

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
  "password": "password123",
  "phone_number": "085100000001"
}
```

Response:

```json
{
  "status": "success",
  "message": "consumer registered successfully"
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
  "password": "password123"
}
```

Response:

```json
{
  "status": "success",
  "data": {
    "token": "...",
    "expired_at": "..."
  }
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

---

## Profile

```
GET /api/v1/profile
```

---

# 🏪 MERCHANT MODULE

## Create Merchant

```
POST /api/v1/merchant
```

Request:

```json
{
  "name": "Blibli",
  "merchant_code": "M0001"
}
```

---

## Get All Merchant

```
GET /api/v1/merchant
```

---

## Suspend Merchant

```
PATCH /api/v1/merchant/:id/suspend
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

---

# 💰 WALLET MODULE

## Top-Up Balance

```
POST /api/v1/topup
```

Request:

```json
{
  "amount": 10000,
  "phone_number": "085100000001"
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

---

# 💳 TRANSACTION MODULE

## Initiate Transaction

```
POST /api/v1/transactions
```

Request:

```json
{
  "reference_no": "REF001",
  "merchant_code": "M0001",
  "amount": 5000,
  "phone_number": "085100000001"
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
  "reference_no": "REF001",
  "merchant_code": "M0001",
  "phone_number": "085100000001"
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
  "reference_no": "REF001",
  "merchant_code": "M0001",
  "phone_number": "085100000001",
  "amount": 2000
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

---

# 📊 Business Flow

## Payment Flow

```
Initiated → Capture → Refund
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

# 📌 Catatan

Project ini menggunakan:

- SQL Transaction (`BEGIN`, `COMMIT`, `ROLLBACK`)
- Row Lock (`FOR UPDATE`)
- JWT Session Handling
- Foreign Key Constraint

Semua transaksi finansial dilakukan secara atomic untuk menjaga konsistensi data.

---
