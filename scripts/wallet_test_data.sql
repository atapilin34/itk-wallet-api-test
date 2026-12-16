-- Тестовые данные для wallet-api
-- Запуск (пример):
-- psql -h localhost -p 5432 -U postgres -d wallets -f scripts/wallet_test_data.sql

BEGIN;

CREATE TABLE IF NOT EXISTS wallets (
    uuid UUID PRIMARY KEY,
    amount BIGINT NOT NULL DEFAULT 0 CHECK (amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Тестовые кошельки (amount в минимальных единицах, например копейках)
INSERT INTO wallets (uuid, amount, created_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 100000, NOW()), -- достаточный баланс
    ('22222222-2222-2222-2222-222222222222', 500,    NOW()), -- небольшой баланс
    ('33333333-3333-3333-3333-333333333333', 0,      NOW())  -- нулевой баланс
ON CONFLICT (uuid) DO UPDATE
SET amount = EXCLUDED.amount,
    created_at = EXCLUDED.created_at;

COMMIT;

-- Проверка:
-- SELECT * FROM wallets ORDER BY uuid;
