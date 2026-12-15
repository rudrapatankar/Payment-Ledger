package domain

import (
	"encoding/json"
	"time"
	"uuid"
)

type Account struct {
	Id         uuid.UUID
	Owner_name string
	Balance    int64
	Currency   string
	Created_at time.Time
}
type Transaction struct {
	Id              uuid.UUID
	From_account_id uuid.UUID
	To_account_id   uuid.UUID
	Amount          int64
	Status          string
	Created_at      time.Time
}
type LedgerEntry struct {
	Id             uuid.UUID
	Transaction_id uuid.UUID
	Account_id     uuid.UUID
	Amount         int64
	Created_at     time.Time
}
type IdempotencyRecord struct {
	Key            string          `json:"idempotency_key"`
	ResponseStatus int             `json:"response_status"`
	ResponseBody   json.RawMessage `json:"response_body"`
	CreatedAt      time.Time       `json:"created_at"`
}
