package models

import (
    "time"

    "github.com/google/uuid"
)

// OrderStatus indicates current status of an order
type OrderStatus string

const (
    OrderPending   OrderStatus = "PENDING"
    OrderConfirmed OrderStatus = "CONFIRMED"
    OrderPreparing OrderStatus = "PREPARING"
    OrderReady     OrderStatus = "READY"
    OrderServed   OrderStatus = "SERVED"
    OrderCompleted OrderStatus = "COMPLETED"
    OrderCancelled OrderStatus = "CANCELLED"
)

// OrderType
type OrderType string

const (
    OrderDineIn   OrderType = "DINE_IN"
    OrderTakeAway OrderType = "TAKEAWAY"
    OrderDelivery OrderType = "DELIVERY"
)

// Order represents a customer order
type Order struct {
    ID            uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
    OrderNumber   string      `gorm:"uniqueIndex" json:"order_number"`
    RestaurantID  uuid.UUID  `json:"restaurant_id"`
    TableID       *uuid.UUID `json:"table_id"`
    CustomerID    *uuid.UUID `json:"customer_id"`
    OrderType     OrderType   `json:"order_type"`
    Status        OrderStatus `json:"status"`
    Subtotal      float64     `json:"subtotal"`
    Tax           float64     `json:"tax"`
    Discount      float64     `json:"discount"`
    Total         float64     `json:"total"`
    Notes         string      `json:"notes"`
    CreatedAt     time.Time   `json:"created_at"`
    UpdatedAt     time.Time   `json:"updated_at"`
}

// OrderItem represents a single menu item in an order
type OrderItem struct {
    ID         uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    OrderID    uuid.UUID `json:"order_id"`
    MenuItemID uuid.UUID `json:"menu_item_id"`
    Quantity   int       `json:"quantity"`
    UnitPrice  float64   `json:"unit_price"`
    Subtotal   float64   `json:"subtotal"`
    Notes      string    `json:"notes"`
}

// KitchenQueueEntry represents an order in the kitchen queue
type KitchenQueueEntry struct {
    ID          uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    OrderID     uuid.UUID `json:"order_id"`
    CreatedAt   time.Time `json:"created_at"`
    Status      string    `json:"status"`
}

// PaymentMethod
type PaymentMethod string

const (
    PaymentCash        PaymentMethod = "CASH"
    PaymentCard        PaymentMethod = "CARD"
    PaymentQRIS        PaymentMethod = "QRIS"
    PaymentBankTransfer PaymentMethod = "BANK_TRANSFER"
)

// Payment represents a payment transaction for an order
type Payment struct {
    ID                 uuid.UUID      `gorm:"type:char(36);primaryKey" json:"id"`
    OrderID            uuid.UUID      `json:"order_id"`
    Method             PaymentMethod  `json:"method"`
    Amount             float64        `json:"amount"`
    Status             string         `json:"status"`
    TransactionRef     string         `json:"transaction_reference"`
    PaidAt             *time.Time     `json:"paid_at"`
    CreatedAt          time.Time      `json:"created_at"`
    UpdatedAt          time.Time      `json:"updated_at"`
}

// InventoryItem
type InventoryItem struct {
    ID             uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    RestaurantID   uuid.UUID `json:"restaurant_id"`
    Name           string    `json:"name"`
    Unit           string    `json:"unit"`
    Quantity       float64   `json:"quantity"`
    MinimumStock   float64   `json:"minimum_stock"`
    Active         bool      `json:"active"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}

// StockMovement
type StockMovement struct {
    ID              uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    InventoryItemID uuid.UUID `json:"inventory_item_id"`
    MovementType    string    `json:"movement_type"`
    Quantity        float64   `json:"quantity"`
    Reference       string    `json:"reference"`
    CreatedAt       time.Time `json:"created_at"`
}
