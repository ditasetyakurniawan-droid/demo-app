package service

import (
    "context"
    "errors"

    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/repo"
)

// OrderService provides business logic around Orders
type OrderService struct{ R repo.OrderRepo }

func NewOrderService(r repo.OrderRepo) OrderService { return OrderService{R:r} }

func (s OrderService) Create(ctx context.Context, o *models.Order) error {
    // validate price totals
    if o.Total < 0 {
        return errors.New("total cannot be negative")
    }
    // further validation would go here
    return s.R.Create(o)
}

func (s OrderService) UpdateStatus(ctx context.Context, id string, status models.OrderStatus) (*models.Order, error) {
    o, err := s.R.FindByID(id)
    if err != nil {
        return nil, err
    }
    o.Status = status
    if err := s.R.DB.Save(o).Error; err != nil {
        return nil, err
    }
    return o, nil
}

// Additional service methods omitted for brevity
