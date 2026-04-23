package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	repo "github.com/nainghtetlinn/go-ecommerce/internal/adapters/postgresql/sqlc"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product has not enough stock")
)

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error) {
	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("customer ID is required")
	}
	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one item is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	// create an order
	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}

	// look for the product if exists
	for _, item := range tempOrder.Items {
		product, err := qtx.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}

		if product.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		// create order item
		_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:    order.ID,
			ProductID:  item.ProductID,
			Quantity:   item.Quantity,
			PriceCents: product.PriceInCenters,
		})
		if err != nil {
			return repo.Order{}, err
		}

		_, err = qtx.UpdateProductStockByID(ctx, repo.UpdateProductStockByIDParams{
			ID:       item.ProductID,
			Quantity: item.Quantity,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return repo.Order{}, ErrProductNoStock
			}
			return repo.Order{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return repo.Order{}, err
	}

	return order, nil
}

func (s *svc) ListOrders(ctx context.Context) ([]OrderWithItems, error) {
	rows, err := s.repo.ListOrders(ctx)
	if err != nil {
		return nil, err
	}

	orders := make([]OrderWithItems, 0)
	var current *OrderWithItems
	var currentOrderID int64

	for _, row := range rows {
		if current == nil || row.OrderID != currentOrderID {
			orders = append(orders, OrderWithItems{
				ID:         row.OrderID,
				CustomerID: row.CustomerID,
				Total:      0,
				CreatedAt:  row.CreatedAt,
				Items:      make([]OrderItem, 0),
			})
			current = &orders[len(orders)-1]
			currentOrderID = row.OrderID
		}

		if row.OrderItemID.Valid {
			if !row.OrderItemProductID.Valid || !row.OrderItemQuantity.Valid || !row.OrderItemPriceCents.Valid {
				continue
			}

			current.Items = append(current.Items, OrderItem{
				ID:         row.OrderItemID.Int64,
				ProductID:  row.OrderItemProductID.Int64,
				Quantity:   row.OrderItemQuantity.Int32,
				PriceCents: row.OrderItemPriceCents.Int32,
			})
			current.Total += int64(row.OrderItemQuantity.Int32) * int64(row.OrderItemPriceCents.Int32)
		}
	}

	return orders, nil
}
