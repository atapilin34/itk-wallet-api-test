package models

type Wallet struct {
	UUID			int `json:"uuid"`
	OperationType	string `json:"title"`
	Amount			int   `json:"amount"`
	CreatedAt		string `json:"created_at,omitempty"`
}