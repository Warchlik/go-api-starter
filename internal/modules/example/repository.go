package example

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		db: pool,
	}
}

func (rep *Repository) FindAll(ctx context.Context) ([]Example, error) {
	panic("to implement")
}

func (rep *Repository) FindByID(ctx context.Context, id int64) (Example, error) {
	panic("to implement")
}

func (rep *Repository) Update(ctx context.Context, id int64, data UpdateInput) (Example, error) {
	panic("to implement")
}

func (rep *Repository) Create(ctx context.Context, data CreateInput) (Example, error) {
	panic("to implement")
}

func (rep *Repository) Delete(ctx context.Context, id int64) error {
	panic("to implement")
}
