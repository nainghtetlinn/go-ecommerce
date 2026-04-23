package orders

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/nainghtetlinn/go-ecommerce/internal/adapters/postgresql/sqlc"
)

type OrderItem struct {
	ID         int64 `json:"id"`
	ProductID  int64 `json:"productId"`
	Quantity   int32 `json:"quantity"`
	PriceCents int32 `json:"priceCents"`
}

type OrderWithItems struct {
	ID         int64              `json:"id"`
	CustomerID int64              `json:"customerId"`
	Total      int64              `json:"total"`
	CreatedAt  pgtype.Timestamptz `json:"createdAt"`
	Items      []OrderItem        `json:"items"`
}

type orderItem struct {
	ProductID int64 `json:"productId"`
	Quantity  int32 `json:"quantity"`
}

type createOrderParams struct {
	CustomerID int64       `json:"customerId"`
	Items      []orderItem `json:"items"`
}

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error)
	ListOrders(ctx context.Context) ([]OrderWithItems, error)
}
