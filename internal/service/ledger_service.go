package service

import (
	"Payment-Ledger/internal/domain"
	"context"
	"strings"
	"uuid"
)

type LedgerRepository interface {
	CreateAccount(
		ctx context.Context,
		owner_name string,
		balance int64,
		currency string,
	) (*domain.Account, error)
	GetAccountByID(
		ctx context.Context,
		id uuid.UUID,
	) (*domain.Account, error)
	GetLedgerEntriesByAccountID(
		ctx context.Context,
		accountID uuid.UUID,
	) ([]domain.LedgerEntry, error)
	TransferMoney(
		ctx context.Context,
		fromID uuid.UUID,
		toID uuid.UUID,
		amount int64,
		idempotencyKey string,
	) (*domain.Transaction, error)
	GetIdempotencyRecord(
		ctx context.Context,
		key string,
	) (*domain.IdempotencyRecord, error)
}

type LedgerService struct {
	repo LedgerRepository
}

func NewLedgerService(repo LedgerRepository) *LedgerService {
	return &LedgerService{repo: repo}
}

func (s *LedgerService) CreateAccount(ctx context.Context, ownerName string, balance int64, currency string) (*domain.Account, error) {
	ownerName = strings.TrimSpace(ownerName)
	if ownerName == "" || balance < 0 {
		return nil, domain.ErrInvalidTransfer
	}
	currency = strings.TrimSpace(currency)
	if currency == "" {
		currency = "INR"
	}
	strings.ToUpper(currency)
	return s.repo.CreateAccount(ctx, ownerName, balance, currency)
}

func (s *LedgerService) GetAccountDetails(ctx context.Context, id uuid.UUID) (*domain.Account, []domain.LedgerEntry, error) {
	acc, err := s.repo.GetAccountByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	entries, err := s.repo.GetLedgerEntriesByAccountID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return acc, entries, nil
}

func (s *LedgerService) Transfer(ctx context.Context, fromID uuid.UUID, toID uuid.UUID, amount int64, idempotencyKey string) (*domain.Transaction, *domain.IdempotencyRecord, error) {

	if idempotencyKey != "" {
		existing, err := s.repo.GetIdempotencyRecord(ctx, idempotencyKey)
		if err != nil {
			return nil, nil, err
		}
		if existing != nil {
			return nil, existing, nil // Cache hit: return stored status & JSON body
		}
	}

	if amount <= 0 || fromID == toID {
		return nil, nil, domain.ErrInvalidTransfer
	}

	sender, err := s.repo.GetAccountByID(ctx, fromID)
	if err != nil {
		return nil, nil, err
	}
	if sender.Balance < amount {
		return nil, nil, domain.ErrInsufficientFunds
	}

	receiver, err := s.repo.GetAccountByID(ctx, toID)
	if err != nil {
		return nil, nil, err
	}
	if sender.Currency != receiver.Currency {
		return nil, nil, domain.ErrInvalidTransfer
	}

	txn, err := s.repo.TransferMoney(ctx, fromID, toID, amount, idempotencyKey)
	if err != nil {
		return nil, nil, err
	}
	return txn, nil, nil
}
