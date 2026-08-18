package models

import (
    "github.com/google/uuid"
)

// User represents application user
type User struct {
    ID       uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
    Username string    `gorm:"uniqueIndex" json:"username"`
    Password string    `json:"-"`
    Role     string    `json:"role"`
}
