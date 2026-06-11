package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqbal2604/backend/internal/domain"
	"github.com/jmoiron/sqlx"
)

type itemRepository struct {
	db *sqlx.DB
}

func NewItemRepository(db *sqlx.DB) domain.ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) FindAll(ctx context.Context) ([]domain.Item, error) {
	items := []domain.Item{}
	query := `SELECT id, name, description, created_at, updated_at FROM items ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &items, query)
	return items, err
}

func (r *itemRepository) FindByID(ctx context.Context, id string) (*domain.Item, error) {
	item := &domain.Item{}
	query := `SELECT id, name, description, created_at, updated_at FROM items WHERE id = $1`
	err := r.db.GetContext(ctx, item, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func (r *itemRepository) Create(ctx context.Context, item *domain.Item) error {
	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()

	query := `INSERT INTO items (id, name, description, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, item.ID, item.Name, item.Description, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *itemRepository) Update(ctx context.Context, item *domain.Item) error {
	item.UpdatedAt = time.Now()
	query := `UPDATE items SET name=$1, description=$2, updated_at=$3 WHERE id=$4`
	_, err := r.db.ExecContext(ctx, query, item.Name, item.Description, item.UpdatedAt, item.ID)
	return err
}

func (r *itemRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM items WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
