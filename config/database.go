package config

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Println("DATABASE_URL not found, using local database")
		connStr =
			"host=localhost port=5432 user=postgres password=admin dbname=authpayment sslmode=disable"
	} else {
		log.Println("Using Railway database")
	}

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	// Connection Pooling
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(5 * time.Minute)

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}
	log.Println("Database connected")
	InitTables()
}

func InitTables() {

	queries := []string{

		// merchant (PARENT) TIMESTAMPTZ 
		`
		CREATE TABLE IF NOT EXISTS merchant (
		    id SERIAL PRIMARY KEY,
		    name VARCHAR(100) NOT NULL,
		    merchant_code VARCHAR(50) UNIQUE NOT NULL,
		    status VARCHAR(20) NOT NULL 
		        CHECK (status IN ('ACTIVE','SUSPENDED')),
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMPTZ NULL
		);
		`,

		// consumer (PARENT)
		`
		CREATE TABLE IF NOT EXISTS consumer (
		    id SERIAL PRIMARY KEY,
		    name VARCHAR(100) NOT NULL,
		    username VARCHAR(50) UNIQUE NOT NULL,
		    password_hash TEXT NOT NULL,
		    phone_number VARCHAR(20),
		    balance NUMERIC(15,2) DEFAULT 0,
		    status VARCHAR(20) NOT NULL 
		        CHECK (status IN ('ACTIVE','CLOSED')),
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMPTZ NULL,
		    deleted_at TIMESTAMPTZ NULL
		);
		`,

		// login_session (depends consumer)
		`
		CREATE TABLE IF NOT EXISTS login_session (
		    id SERIAL PRIMARY KEY,
		    consumer_id INT NOT NULL,
		    token TEXT NOT NULL,
		    expired_at TIMESTAMPTZ NOT NULL,
		    revoked_at TIMESTAMPTZ NULL,
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    CONSTRAINT fk_session_consumer
		        FOREIGN KEY (consumer_id)
		        REFERENCES consumer(id)
		);
		`,

		// linkage (depends consumer + merchant)
		`
		CREATE TABLE IF NOT EXISTS consumer_merchant_linkage (
		    id SERIAL PRIMARY KEY,
		    consumer_id INT NOT NULL,
		    merchant_id INT NOT NULL,
		    status VARCHAR(20) NOT NULL
		        CHECK (status IN ('LINKED','UNLINKED')),
		    linked_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    unlinked_at TIMESTAMPTZ NULL,
		    CONSTRAINT fk_linkage_consumer
		        FOREIGN KEY (consumer_id)
		        REFERENCES consumer(id),
		    CONSTRAINT fk_linkage_merchant
		        FOREIGN KEY (merchant_id)
		        REFERENCES merchant(id),
		    CONSTRAINT unique_linkage
		        UNIQUE (consumer_id, merchant_id)
		);
		`,

		// transactions (depends consumer + merchant)
		`
		CREATE TABLE IF NOT EXISTS transactions (
		    id SERIAL PRIMARY KEY,
		    reference_no VARCHAR(100) UNIQUE NOT NULL,
		    consumer_id INT NOT NULL,
		    merchant_id INT NOT NULL,
		    amount NUMERIC(15,2) NOT NULL,
		    refunded_amount NUMERIC(15,2) DEFAULT 0,
		    status VARCHAR(30) NOT NULL
		        CHECK (status IN (
		            'INITIATED',
		            'CAPTURED',
		            'RESERVE_REFUND',
		            'REFUNDED',
		            'VOID'
		        )),
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
			captured_at TIMESTAMPTZ NULL,
			refunded_at TIMESTAMPTZ NULL,
			voided_at TIMESTAMPTZ NULL,
		    updated_at TIMESTAMPTZ NULL,
			expired_at TIMESTAMPTZ NOT NULL,
		    deleted_at TIMESTAMPTZ NULL,
		    CONSTRAINT fk_transaction_consumer
		        FOREIGN KEY (consumer_id)
		        REFERENCES consumer(id),
		    CONSTRAINT fk_transaction_merchant
		        FOREIGN KEY (merchant_id)
		        REFERENCES merchant(id)
		);
		`,

		// transaction_histories (depends transaction)
		`
		CREATE TABLE IF NOT EXISTS transaction_histories (
		    id SERIAL PRIMARY KEY,
		    consumer_id INT NOT NULL,
		    transaction_id INT NULL,
		    type VARCHAR(10) NOT NULL
		        CHECK (type IN ('DEBIT','CREDIT')),
		    amount NUMERIC(15,2) NOT NULL,
		    balance_before NUMERIC(15,2) NOT NULL,
		    balance_after NUMERIC(15,2) NOT NULL,
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    CONSTRAINT fk_history_consumer
		        FOREIGN KEY (consumer_id)
		        REFERENCES consumer(id),
		    CONSTRAINT fk_history_transaction
		        FOREIGN KEY (transaction_id)
		        REFERENCES transactions(id)
		);
		`,

		// topup (depends consumer)
		`
		CREATE TABLE IF NOT EXISTS topup (
		    id SERIAL PRIMARY KEY,
		    consumer_id INT NOT NULL,
		    amount NUMERIC(15,2) NOT NULL,
		    status VARCHAR(20) NOT NULL
		        CHECK (status IN ('SUCCESS','FAILED')),
		    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMPTZ NULL,
		    CONSTRAINT fk_topup_consumer
		        FOREIGN KEY (consumer_id)
		        REFERENCES consumer(id)
		);
		`,
	}

	for _, q := range queries {
		_, err := DB.Exec(q)
		if err != nil {
			log.Fatal("Error creating table:", err)
		}
	}
	log.Println("All tables ensured (created if not exists)")
}