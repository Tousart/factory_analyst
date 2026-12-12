package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository - журнал событий в PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}
