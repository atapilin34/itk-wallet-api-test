package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"wallet-api/internal/db"
)

type mockStore struct {
	setFn func(uuid string, operationType string, amount int64) error
	getFn func(uuid string) (*db.Wallet, error)
}

func (m *mockStore) SetWalletOperation(uuid string, operationType string, amount int64) error {
	return m.setFn(uuid, operationType, amount)
}

func (m *mockStore) GetWalletInfo(uuid string) (*db.Wallet, error) {
	return m.getFn(uuid)
}

func TestWalletOperation_DepositSuccess(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error {
			if uuid != "11111111-1111-1111-1111-111111111111" {
				t.Fatalf("unexpected uuid: %s", uuid)
			}
			if operationType != "DEPOSIT" {
				t.Fatalf("unexpected operationType: %s", operationType)
			}
			if amount != 100 {
				t.Fatalf("unexpected amount: %d", amount)
			}
			return nil
		},
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	body := []byte(`{"walletId":"11111111-1111-1111-1111-111111111111","operationType":"DEPOSIT","amount":100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.WalletOperation(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Fatalf("expected status ok, got %v", resp)
	}
}

func TestWalletOperation_WithdrawInsufficientFunds(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error {
			return db.ErrInsufficientFunds
		},
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	body := []byte(`{"walletId":"11111111-1111-1111-1111-111111111111","operationType":"WITHDRAW","amount":100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.WalletOperation(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestWalletOperation_WalletNotFound(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error {
			return db.ErrWalletNotFound
		},
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	body := []byte(`{"walletId":"missing","operationType":"DEPOSIT","amount":100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.WalletOperation(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestWalletOperation_InvalidJSON(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader([]byte(`{`)))
	w := httptest.NewRecorder()
	h.WalletOperation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestWalletOperation_InvalidOperationType(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	body := []byte(`{"walletId":"11111111-1111-1111-1111-111111111111","operationType":"BAD","amount":100}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.WalletOperation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestWalletOperation_InvalidAmount(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	body := []byte(`{"walletId":"11111111-1111-1111-1111-111111111111","operationType":"DEPOSIT","amount":0}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.WalletOperation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestWalletItem_Success(t *testing.T) {
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) {
			return &db.Wallet{Wallet: struct {
				UUID      string    `json:"uuid"`
				Amount    int64     `json:"amount"`
				CreatedAt time.Time `json:"created_at"`
			}{UUID: uuid, Amount: 500, CreatedAt: createdAt}}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/11111111-1111-1111-1111-111111111111", nil)
	req.SetPathValue("uuid", "11111111-1111-1111-1111-111111111111")
	w := httptest.NewRecorder()

	h.WalletItem(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp["uuid"] != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("unexpected uuid: %v", resp["uuid"])
	}
	if resp["amount"].(float64) != 500 {
		t.Fatalf("unexpected amount: %v", resp["amount"])
	}
}

func TestWalletItem_NotFound(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) { return nil, db.ErrWalletNotFound },
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/missing", nil)
	req.SetPathValue("uuid", "missing")
	w := httptest.NewRecorder()
	h.WalletItem(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestWalletItem_MissingUUID(t *testing.T) {
	h := New(&mockStore{
		setFn: func(uuid string, operationType string, amount int64) error { return nil },
		getFn: func(uuid string) (*db.Wallet, error) { return nil, nil },
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/", nil)
	w := httptest.NewRecorder()
	h.WalletItem(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}
