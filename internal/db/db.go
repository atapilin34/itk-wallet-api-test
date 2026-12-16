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

type Wallet struct {
	models.Wallet
}

// getEnv получает значение переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// InitDB инициализирует подключение к базе данных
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
	// ограничиваем открытые соединения с БД
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

// CloseDB закрывает соединение с базой данных
func CloseDB() {
	if db != nil {
		db.Close()
	}
}

// Операции с wallet
func SetWalletOperation(uuid string, operationType string, amount float32) error {
	if amount <= 0 {
		return errors.New("сумма должна быть больше нуля")
	}

	switch operationType {
	// Операция пополнения
	case "DEPOSIT":
		var newBalance float32

		err := db.QueryRow(`
			UPDATE wallets
			SET amount = amount + $1
			WHERE uuid = $2
			RETURNING amount
		`, amount, uuid).Scan(&newBalance)

		// проверка на существование результата
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWalletNotFound
		}
		if err != nil {
			return fmt.Errorf("Ошибка пополнения: %w", err)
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
		// проверка на существование результата
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("Ошибка вывода: %w", err)
		}

		// UPDATE не затронул строку: либо кошелька нет, либо денег недостаточно.
		var exists bool
		if err := db.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM wallets WHERE uuid = $1)`,
			uuid,
		).Scan(&exists); err != nil {
			return fmt.Errorf("Проверка кошелька: %w", err)
		}

		if !exists {
			return fmt.Errorf("Кошелек не найден")
		}

		return fmt.Errorf("Произошла ошибка: %w", err)

	default:
		return fmt.Errorf("неверный тип операции: %s", operationType)
	}
}

// Получение по uuid данных о кошельке
func GetWalletInfo(uuid string) (*Wallet, error) {
	query := `SELECT uuid, amount FROM wallets WHERE uuid = $1`
	wallet := &Wallet{}

	err := db.QueryRow(query, uuid).Scan(&wallet.UUID, &wallet.Amount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Кошелек не найден")
		}
		return nil, fmt.Errorf("get wallet: %w", err)
	}

	return wallet, nil
}
