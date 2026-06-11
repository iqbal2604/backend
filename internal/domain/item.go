package domain

import (
	"context"
	"time"
)

// ============================================================
// ENTITY — ganti field sesuai kebutuhan soal
// ============================================================

type Item struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// ============================================================
// REQUEST / RESPONSE DTO
// ============================================================

type CreateItemRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateItemRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ============================================================
// REPOSITORY INTERFACE
// ============================================================

type ItemRepository interface {
	FindAll(ctx context.Context) ([]Item, error)
	FindByID(ctx context.Context, id string) (*Item, error)
	Create(ctx context.Context, item *Item) error
	Update(ctx context.Context, item *Item) error
	Delete(ctx context.Context, id string) error
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type ItemUsecase interface {
	GetAll(ctx context.Context) ([]Item, error)
	GetByID(ctx context.Context, id string) (*Item, error)
	Create(ctx context.Context, req CreateItemRequest) (*Item, error)
	Update(ctx context.Context, id string, req UpdateItemRequest) (*Item, error)
	Delete(ctx context.Context, id string) error
}
