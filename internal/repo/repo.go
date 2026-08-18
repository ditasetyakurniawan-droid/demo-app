package repo

import (
    "time"

    "gorm.io/gorm"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
)

// OrderRepo handles persistence for orders
type OrderRepo struct{ DB *gorm.DB }

func NewOrderRepo(db *gorm.DB) OrderRepo { return OrderRepo{DB:db} }

func (r OrderRepo) Create(o *models.Order) error { return r.DB.Create(o).Error }
func (r OrderRepo) FindByID(id string) (*models.Order, error) {
    var o models.Order
    if err := r.DB.Preload("OrderItems").First(&o, "id = ?", id).Error; err != nil {
        return nil, err
    }
    return &o, nil
}
// Additional CRUD methods omitted for brevity

// OrderItemRepo
// ... similar pattern

// KitchenRepo
// ...

// PaymentRepo
// ...

// InventoryRepo
// ...

// ReportRepo
// ...

// For brevity only OrderRepo shown
