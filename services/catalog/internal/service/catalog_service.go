package service

import (
	"context"
	"errors"
	"strings"

	"plazaco/services/catalog/internal/domain"
	"plazaco/services/catalog/internal/repository"
)

type CatalogService struct {
	repo repository.ProductRepository
}

func NewCatalogService(repo repository.ProductRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) CreateProduct(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	clean, err := normalizeCreate(in)
	if err != nil {
		return domain.Product{}, err
	}
	return s.repo.Create(ctx, clean)
}

func (s *CatalogService) ListProducts(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *CatalogService) GetProduct(ctx context.Context, id int64) (domain.Product, error) {
	if id <= 0 {
		return domain.Product{}, errors.New("invalid product id")
	}
	return s.repo.GetByID(ctx, id)
}

func normalizeCreate(in domain.CreateProductInput) (domain.CreateProductInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.SellerID <= 0 {
		return domain.CreateProductInput{}, errors.New("seller_id is required")
	}
	if in.Title == "" {
		return domain.CreateProductInput{}, errors.New("title is required")
	}
	if in.PriceCents <= 0 {
		return domain.CreateProductInput{}, errors.New("price_cents must be positive")
	}
	if in.Currency == "" {
		in.Currency = "COP"
	}
	return in, nil
}
