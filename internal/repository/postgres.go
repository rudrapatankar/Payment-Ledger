package repository

import (
	"Payment-Ledger/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateAccount(
	ctx context.Context,
	owner_name string,
	balance int64,
	currency string,
) (*domain.Account, error) {
	id := uuid.New()
	var acc domain.Account
	query := `INSERT INTO accounts(id,owner_name,balance,currency) VALUES($1, $2, $3, $4) RETURNING id,owner_name,balance,currency,created_at`
	err := r.pool.QueryRow(
		ctx, query, id, owner_name, balance, currency,
	).Scan(&acc.Id, &acc.Owner_name, &acc.Balance, &acc.Currency, &acc.Created_at)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *PostgresRepository) GetAccountByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Account, error) {
	var acc domain.Account
	query := "SELECT id,owner_name,balance,currency,created_at FROM accounts WHERE id=$1"
	err := r.pool.QueryRow(
		ctx, query, id).Scan(
		&acc.Id, &acc.Owner_name, &acc.Balance, &acc.Currency, &acc.Created_at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}
	return &acc, nil
}

func (r *PostgresRepository) GetLedgerEntriesByAccountID(
	ctx context.Context,
	accountID uuid.UUID,
) ([]domain.LedgerEntry, error) {
	query := "SELECT id,transaction_id,account_id,amount,created_at FROM ledger_entries WHERE account_id=$1 ORDER BY created_at DESC"
	rows, err := r.pool.Query(
		ctx, query, accountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []domain.LedgerEntry{}
	for rows.Next() {
		var e domain.LedgerEntry
		if err := rows.Scan(&e.Id, &e.Transaction_id, &e.Account_id, &e.Amount, &e.Created_at); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}
func (r *PostgresRepository) TransferMoney(
	ctx context.Context,
	fromID uuid.UUID,
	toID uuid.UUID,
	amount int64,
	idempotencyKey string,
) (*domain.Transaction, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	var txn domain.Transaction
	defer tx.Rollback(ctx)

	//Determining the Lock Order. This helps to prevent deadlocks
	firstID, secondID := fromID, toID
	if firstID.String() > secondID.String() {
		firstID, secondID = toID, fromID
	}

	accounts := make(map[uuid.UUID]domain.Account, 2)

	lockQuery := "SELECT id,owner_name,balance,currency,created_at FROM accounts WHERE id =$1 FOR UPDATE"

	for _, id := range []uuid.UUID{firstID, secondID} {
		var acc domain.Account
		err := tx.QueryRow(ctx, lockQuery, id).Scan(
			&acc.Id,
			&acc.Owner_name,
			&acc.Balance,
			&acc.Currency,
			&acc.Created_at,
		)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, domain.ErrAccountNotFound
			}
			return nil, err
		}
		accounts[id] = acc
	}
	sender := accounts[fromID]
	receiver := accounts[toID]

	if sender.Balance < amount {
		return nil, domain.ErrInsufficientFunds
	}

	if sender.Currency != receiver.Currency {
		return nil, domain.ErrInvalidTransfer
	}

	txID := uuid.New()
	query := "INSERT INTO transactions(id,from_account_id,to_account_id,amount,status) VALUES($1,$2,$3,$4,'COMPLETED') RETURNING id,from_account_id,to_account_id,amount,status,created_at"
	err = tx.QueryRow(ctx, query, txID, fromID, toID, amount).Scan(&txn.Id, &txn.From_account_id, &txn.To_account_id, &txn.Amount, &txn.Status, &txn.Created_at)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, "INSERT INTO ledger_entries(id,transaction_id,account_id,amount) VALUES($1,$2,$3,$4)", uuid.New(), txID, fromID, -amount)
	if err != nil {
		return nil, err
	}
	//above _,err and if err!=nil is for taking money from sender's account for ledger entry database

	_, err = tx.Exec(ctx, "INSERT INTO ledger_entries(id,transaction_id,account_id,amount) VALUES($1,$2,$3,$4)", uuid.New(), txID, toID, amount)
	if err != nil {
		return nil, err
	}
	//above _,err and if err!=nil is for taking money to receiver's account for the ledger entry database

	_, err = tx.Exec(ctx, "UPDATE accounts SET balance=balance-$1 WHERE id=$2", amount, fromID)
	if err != nil {
		return nil, err
	}
	//above _,err and if err!=nil is for taking money from sender's account for account database

	_, err = tx.Exec(ctx, "UPDATE accounts SET balance=balance+$1 WHERE id=$2", amount, toID)
	if err != nil {
		return nil, err
	}

	if idempotencyKey != "" {
		respBytes, err := json.Marshal(txn)
		if err != nil {
			return nil, err
		}
		idemQuery := "INSERT INTO idempotency_records(idempotency_key,response_status,response_body) VALUES($1,$2,$3)"
		_, err = tx.Exec(ctx, idemQuery, idempotencyKey, 201, respBytes)
		if err != nil {
			return nil, err
		}
	}

	//above _,err and if err!=nil is for taking money to receiver's account for account database
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &txn, nil
}

func (r *PostgresRepository) GetIdempotencyRecord(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	query := "SELECT idempotency_key,response_status,response_body,created_at FROM idempotency_records WHERE idempotency_key=$1"

	var rec domain.IdempotencyRecord
	err := r.pool.QueryRow(ctx, query, key).Scan(
		&rec.Key,
		&rec.ResponseStatus,
		&rec.ResponseBody,
		&rec.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &rec, nil

}
