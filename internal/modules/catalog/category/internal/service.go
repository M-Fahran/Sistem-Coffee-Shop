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

func (s *Service) GetAll(ctx context.Context) ([]Category, error) {
	categories, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kategori: %w", err)
	}
	return categories, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (Category, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Category{}, fmt.Errorf("gagal mengambil kategori (ID: %d): %w", id, err)
	}
	return c, nil
}

func (s *Service) Create(ctx context.Context, req Request) (*Category, error) {
	c := &Category{Name: req.Name}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, fmt.Errorf("gagal membuat kategori baru: %w", err)
	}
	return c, nil
}

func (s *Service) Update(ctx context.Context, id int64, req Request) error {
	c := &Category{ID: id, Name: req.Name}
	if err := s.repo.Update(ctx, c); err != nil {
		return fmt.Errorf("gagal mengupdate kategori (ID: %d): %w", id, err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("gagal menghapus kategori (ID: %d): %w", id, err)
	}
	return nil
}
