package domain
import "errors"

var(
	ErrAccountNotFound =errors.New("account not found") 
	ErrInsufficientFunds=errors.New("insufficient funds")
	ErrInvalidTransfer=errors.New("invalid Transfer Request")
	ErrDuplicateIdempotencyKey=errors.New("duplicate Transfer Request")
)