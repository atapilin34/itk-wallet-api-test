package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"
	"wallet-api/internal/models"

	_ "github.com/lib/pq"
)

var db *sql.DB

var (
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type Wallet struct {
	models.Wallet
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// InitDB initializes DB connection and ensures schema exists.
func InitDB() error {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "wallets"),
	)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	// Limit connections for concurrent load.
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(50)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err := ensureSchema(); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to ensure schema: %w", err)
	}

	return nil
}

func ensureSchema() error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS wallets (
			uuid UUID PRIMARY KEY,
			amount BIGINT NOT NULL DEFAULT 0 CHECK (amount >= 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

// CloseDB closes database connection.
func CloseDB() {
	if db != nil {
		_ = db.Close()
	}
}

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) SetWalletOperation(uuid string, operationType string, amount int64) error {
	return SetWalletOperation(uuid, operationType, amount)
}

func (s *Store) GetWalletInfo(uuid string) (*Wallet, error) {
	return GetWalletInfo(uuid)
}

// SetWalletOperation применяет к wallet различные операции.
func SetWalletOperation(uuid string, operationType string, amount int64) error {
	switch operationType {
	case "DEPOSIT":
		var newBalance int64
		err := db.QueryRow(`
			UPDATE wallets
			SET amount = amount + $1
			WHERE uuid = $2
			RETURNING amount
		`, amount, uuid).Scan(&newBalance)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWalletNotFound
		}
		if err != nil {
			return fmt.Errorf("deposit failed: %w", err)
		}
		return nil

	case "WITHDRAW":
		var newBalance int64
		err := db.QueryRow(`
			UPDATE wallets
			SET amount = amount - $1
			WHERE uuid = $2 AND amount >= $1
			RETURNING amount
		`, amount, uuid).Scan(&newBalance)
		if err == nil {
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("withdraw failed: %w", err)
		}

		// Distinguish "wallet not found" from "insufficient funds".
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM wallets WHERE uuid = $1)`, uuid).Scan(&exists); err != nil {
			return fmt.Errorf("Проверка существования wallet не пройдена: %w", err)
		}
		if !exists {
			return ErrWalletNotFound
		}
		return ErrInsufficientFunds

	default:
		return fmt.Errorf("Неизвестный тип операции: %s", operationType)
	}
}

// GetWalletInfo возвращает данные о wallet по UUID.
func GetWalletInfo(uuid string) (*Wallet, error) {
	query := `SELECT uuid, amount, created_at FROM wallets WHERE uuid = $1`
	wallet := &Wallet{}

	err := db.QueryRow(query, uuid).Scan(&wallet.UUID, &wallet.Amount, &wallet.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, fmt.Errorf("get wallet: %w", err)
	}

	return wallet, nil
}
