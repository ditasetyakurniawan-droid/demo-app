package repo

import (
    "gorm.io/gorm"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
)

// UserRepo handles user persistence
type UserRepo struct{ DB *gorm.DB }

func NewUserRepo(db *gorm.DB) UserRepo { return UserRepo{DB:db} }

func (r UserRepo) Create(u *models.User) error { return r.DB.Create(u).Error }
func (r UserRepo) FindByUsername(username string) (*models.User, error) {
    var u models.User
    if err := r.DB.First(&u, "username = ?", username).Error; err != nil {
        return nil, err
    }
    return &u, nil
}
