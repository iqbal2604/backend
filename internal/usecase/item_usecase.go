package usecase

import (
	"context"
	"errors"

	"github.com/iqbal2604/backend/internal/domain"
)

type itemUsecase struct {
	itemRepo domain.ItemRepository
}

func NewItemUsecase(itemRepo domain.ItemRepository) domain.ItemUsecase {
	return &itemUsecase{itemRepo: itemRepo}
}

func (u *itemUsecase) GetAll(ctx context.Context) ([]domain.Item, error) {
	return u.itemRepo.FindAll(ctx)
}

func (u *itemUsecase) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	item, err := u.itemRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("item not found")
	}
	return item, nil
}

func (u *itemUsecase) Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error) {
	item := &domain.Item{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := u.itemRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (u *itemUsecase) Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error) {
	item, err := u.itemRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("item not found")
	}

	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Description != "" {
		item.Description = req.Description
	}

	if err := u.itemRepo.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (u *itemUsecase) Delete(ctx context.Context, id string) error {
	item, err := u.itemRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if item == nil {
		return errors.New("item not found")
	}
	return u.itemRepo.Delete(ctx, id)
}
