package repository
import(
	"context"
	"Payment-Ledger/internal/domain"
	"uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)
type PostgresRepository struct{
	pool *pgxpool.Pool
}
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository{
	return &PostgresRepository{pool: pool}
}

func (r* PostgresRepository)CreateAccount(
	ctx context.Context,
	owner_name string,
	balance int64,
	currency string,
)(*domain.Account, error){
	id:=uuid.New()
	var acc domain.Account
	query:=`INSERT INTO accounts(id,owner_name,balance,currency) VALUES($1, $2, $3, $4) RETURNING id,owner_name,balance,currency,created_at`
	err:=r.pool.QueryRow(
		ctx,query,id,owner_name,balance,currency,
	).Scan(&acc.Id,&acc.Owner_name,&acc.Balance,&acc.Currency,&acc.Created_at,)
	if err != nil { return nil, err }
	return &acc,nil
}


