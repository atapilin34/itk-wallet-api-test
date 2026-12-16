package models

type Wallet struct {
	UUID			int `json:"uuid"`
	OperationType	string `json:"title"`
	Amount			float32   `json:"amount"`
	CreatedAt		string `json:"created_at,omitempty"`
}