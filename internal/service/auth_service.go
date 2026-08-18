package service

import (
    "errors"
    "golang.org/x/crypto/bcrypt"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/models"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/repo"
)

// AuthService
type AuthService struct{ U repo.UserRepo }

func NewAuthService(u repo.UserRepo) AuthService { return AuthService{U:u} }

func (s AuthService) Register(ctx context.Context, username, password, role *string) error {
    hashed, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
    if err != nil { return err }
    return s.U.Create(&models.User{ID: uuid.New(), Username: *username, Password: string(hashed), Role: *role})
}

func (s AuthService) Login(ctx context.Context, username, password *string) (string, error) {
    u, err := s.U.FindByUsername(*username)
    if err != nil { return "", err }
    if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(*password)); err != nil { return "", errors.New("invalid credentials") }
    // placeholder token - in real system use JWT
    return "dummy-token-for " + u.Username, nil
}
