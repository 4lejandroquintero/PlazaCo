package service

import (
	"context"
	"errors"

	"plazaco/services/orders/internal/catalog"
	"plazaco/services/orders/internal/domain"
	"plazaco/services/orders/internal/repository"
)

type OrderService struct {
	repo    repository.OrderRepository
	catalog catalog.Client
}

func NewOrderService(repo repository.OrderRepository, cat catalog.Client) *OrderService {
	return &OrderService{repo: repo, catalog: cat}
}

func (s *OrderService) PlaceOrder(ctx context.Context, in domain.CreateOrderInput) (domain.Order, error) {
	if in.BuyerID <= 0 {
		return domain.Order{}, errors.New("buyer_id is required")
	}
	if in.ProductID <= 0 {
		return domain.Order{}, errors.New("product_id is required")
	}
	if in.Quantity <= 0 {
		return domain.Order{}, errors.New("quantity must be positive")
	}

	product, err := s.catalog.GetProduct(ctx, in.ProductID)
	if err != nil {
		return domain.Order{}, err
	}

	total := product.PriceCents * int64(in.Quantity)
	o := domain.Order{
		BuyerID:    in.BuyerID,
		ProductID:  in.ProductID,
		Quantity:   in.Quantity,
		TotalCents: total,
		Currency:   product.Currency,
	}
	return s.repo.Create(ctx, o)
}

func (s *OrderService) GetOrder(ctx context.Context, id int64) (domain.Order, error) {
	if id <= 0 {
		return domain.Order{}, errors.New("invalid order id")
	}
	return s.repo.GetByID(ctx, id)
}
