package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ProductSnapshot struct {
	ID         int64  `json:"id"`
	PriceCents int64  `json:"price_cents"`
	Currency   string `json:"currency"`
}

type Client interface {
	GetProduct(ctx context.Context, id int64) (ProductSnapshot, error)
}

type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPClient(baseURL string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *HTTPClient) GetProduct(ctx context.Context, id int64) (ProductSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/products/%d", c.baseURL, id), nil)
	if err != nil {
		return ProductSnapshot{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return ProductSnapshot{}, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return ProductSnapshot{}, fmt.Errorf("product not found")
	}
	if res.StatusCode != http.StatusOK {
		return ProductSnapshot{}, fmt.Errorf("catalog returned %d", res.StatusCode)
	}
	var p ProductSnapshot
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		return ProductSnapshot{}, err
	}
	return p, nil
}
