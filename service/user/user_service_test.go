package service

import (
	"errors"
	"testing"

	"Ecommerce/config"
	domain "Ecommerce/domain/user"
	"Ecommerce/dto"
	"Ecommerce/utils"
)

type mockUserRepository struct {
	createErr     error
	getByIDErr    error
	getByEmailErr error

	user *domain.User
}

func (m *mockUserRepository) Create(user *domain.User) error {
	if m.createErr != nil {
		return m.createErr
	}

	user.ID = 1
	return nil
}

func (m *mockUserRepository) GetByID(id uint) (*domain.User, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}

	return m.user, nil
}

func (m *mockUserRepository) GetByEmail(email string) (*domain.User, error) {
	if m.getByEmailErr != nil {
		return nil, m.getByEmailErr
	}

	return m.user, nil
}

func newTestUserService(repo *mockUserRepository) UserService {
	cnf := &config.Config{
		JwtSecertKey: "test-secret-key",
	}

	return NewUserService(repo, cnf)
}

// Register Tests

func TestRegister_Success(t *testing.T) {
	repo := &mockUserRepository{}
	svc := newTestUserService(repo)

	req := &dto.CreateUserRequest{
		FirstName:   "John",
		LastName:    "Doe",
		Email:       "john@example.com",
		Password:    "password123",
		Phone:       "01712345678",
		IsShopOwner: true,
	}

	got, token, err := svc.Register(req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.ID != 1 {
		t.Errorf("expected ID 1, got %d", got.ID)
	}

	if got.Email != req.Email {
		t.Errorf("expected email %s, got %s", req.Email, got.Email)
	}

	if token == "" {
		t.Error("expected JWT token, got empty string")
	}
}

func TestRegister_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		createErr: errors.New("database error"),
	}

	svc := newTestUserService(repo)

	req := &dto.CreateUserRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Password:  "password123",
	}

	got, token, err := svc.Register(req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got != nil {
		t.Errorf("expected nil response, got %+v", got)
	}

	if token != "" {
		t.Error("expected empty token")
	}
}

// Login Tests

func TestLogin_Success(t *testing.T) {
	hashedPassword, err := utils.HashPassword("password123")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo := &mockUserRepository{
		user: &domain.User{
			ID:        1,
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john@example.com",
			Password:  hashedPassword,
		},
	}

	svc := newTestUserService(repo)

	req := &dto.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}

	got, token, err := svc.Login(req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.Email != req.Email {
		t.Errorf("expected email %s, got %s", req.Email, got.Email)
	}

	if token == "" {
		t.Error("expected JWT token, got empty string")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	hashedPassword, err := utils.HashPassword("password123")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repo := &mockUserRepository{
		user: &domain.User{
			ID:       1,
			Email:    "john@example.com",
			Password: hashedPassword,
		},
	}

	svc := newTestUserService(repo)

	req := &dto.LoginRequest{
		Email:    "john@example.com",
		Password: "wrongpassword",
	}

	got, token, err := svc.Login(req)

	if err == nil {
		t.Fatal("expected password error, got nil")
	}

	if got != nil {
		t.Errorf("expected nil response, got %+v", got)
	}

	if token != "" {
		t.Error("expected empty token")
	}
}

func TestLogin_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		getByEmailErr: errors.New("user not found"),
	}

	svc := newTestUserService(repo)

	req := &dto.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}

	got, token, err := svc.Login(req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got != nil || token != "" {
		t.Error("expected nil response and empty token")
	}
}

// GetByID Tests

func TestGetByID_Success(t *testing.T) {
	repo := &mockUserRepository{
		user: &domain.User{
			ID:          1,
			FirstName:   "John",
			LastName:    "Doe",
			Email:       "john@example.com",
			Phone:       "01712345678",
			IsShopOwner: true,
		},
	}

	svc := newTestUserService(repo)

	got, err := svc.GetByID(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.ID != 1 {
		t.Errorf("expected ID 1, got %d", got.ID)
	}

	if got.Email != "john@example.com" {
		t.Errorf("unexpected email: %s", got.Email)
	}
}

func TestGetByID_RepositoryError(t *testing.T) {
	repo := &mockUserRepository{
		getByIDErr: errors.New("user not found"),
	}

	svc := newTestUserService(repo)

	got, err := svc.GetByID(1)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got != nil {
		t.Errorf("expected nil response, got %+v", got)
	}
}
