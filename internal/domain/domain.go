package domain
import(
	"uuid"
	"time"
	"encoding/json"
)
type Account struct{
	Id uuid.UUID
	Owner_name string
	Balance int64
	Currency string
	Created_at time.Time
}
type Transaction struct{
	Id uuid.UUID
	From_account_id uuid.UUID
	To_account_id uuid.UUID
	Amount int64
	Status string
	Created_at time.Time
}
type LedgerEntry struct{
	Id uuid.UUID
	Transaction_id uuid.UUID
	Account_id uuid.UUID
	Amount int64
	Created_at time.Time
}
type IdempotencyRecord struct{
	Idempotency_key uuid.UUID
	Status string
	Response_code *int
	Response_body json.RawMessage
	Created_at time.Time
}