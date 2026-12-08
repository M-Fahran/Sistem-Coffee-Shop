package internal

import (
	"context"
	"fmt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll(ctx context.Context) ([]Addon, error) {
	addons, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar add-on: %w", err)
	}
	return addons, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (Addon, error) {
	a, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Addon{}, fmt.Errorf("gagal mengambil add-on (ID: %d): %w", id, err)
	}
	return a, nil
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Addon, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	a := &Addon{
		Name:     req.Name,
		Price:    req.Price,
		Stock:    req.Stock,
		IsActive: isActive,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, fmt.Errorf("gagal menyimpan add-on ke database: %w", err)
	}
	return a, nil
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateRequest) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("add-on dengan ID %d tidak ditemukan: %w", id, err)
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.Stock != nil {
		existing.Stock = *req.Stock
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, &existing); err != nil {
		return fmt.Errorf("gagal mengupdate add-on (ID: %d): %w", id, err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("gagal menghapus add-on (ID: %d): %w", id, err)
	}
	return nil
}
