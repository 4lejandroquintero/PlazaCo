package domain

import "time"

type Order struct {
	ID         int64     `json:"id"`
	BuyerID    int64     `json:"buyer_id"`
	ProductID  int64     `json:"product_id"`
	Quantity   int       `json:"quantity"`
	TotalCents int64     `json:"total_cents"`
	Currency   string    `json:"currency"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateOrderInput struct {
	BuyerID   int64 `json:"buyer_id"`
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}
