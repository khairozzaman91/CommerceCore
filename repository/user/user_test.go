package repository

import (
	"regexp"
	"testing"
	"time"

	domain "Ecommerce/domain/user"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func setupUserRepository(t *testing.T) (*userRepository, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}

	sqlxDB := sqlx.NewDb(db, "postgres")
	repo := &userRepository{db: sqlxDB}

	cleanup := func() {
		db.Close()
	}

	return repo, mock, cleanup
}

func TestUserRepository_Create(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	user := &domain.User{
		FirstName:   "John",
		LastName:    "Doe",
		Email:       "john@example.com",
		Password:    "hashed-password",
		Phone:       "01700000000",
		IsShopOwner: true,
	}

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT 
	         INTO users 
			 (first_name,last_name,email,password,phone,is_shop_owner) 
            VALUES 
			( $1,$2,$3,$4,$5, $6 ) 
			RETURNING id`,
	)).
		WithArgs(
			"John",
			"Doe",
			"john@example.com",
			"hashed-password",
			"01700000000",
			true,
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err := repo.Create(user)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.ID != 1 {
		t.Errorf("expected ID 1, got %d", user.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_Create_Error(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	user := &domain.User{
		FirstName: "John",
		Email:     "john@example.com",
	}

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT 
	         INTO users 
			 (first_name,last_name,email,password,phone,is_shop_owner) 
            VALUES 
			( $1,$2,$3,$4,$5, $6 ) 
			RETURNING id`,
	)).
		WithArgs(
			"John",
			"",
			"john@example.com",
			"",
			"",
			false,
		).
		WillReturnError(sqlmock.ErrCancelled)

	err := repo.Create(user)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "email",
		"password", "phone", "is_shop_owner",
		"created_at", "updated_at",
	}).AddRow(
		1, "John", "Doe", "john@example.com",
		"hashed-password", "01700000000", true,
		now, now,
	)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM users WHERE id = $1`,
	)).
		WithArgs(uint(1)).
		WillReturnRows(rows)

	user, err := repo.GetByID(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.ID != 1 {
		t.Errorf("expected ID 1, got %d", user.ID)
	}

	if user.Email != "john@example.com" {
		t.Errorf("unexpected email: %s", user.Email)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByID_Error(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM users WHERE id = $1`,
	)).
		WithArgs(uint(1)).
		WillReturnError(sqlmock.ErrCancelled)

	user, err := repo.GetByID(1)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if user != nil {
		t.Errorf("expected nil user, got %+v", user)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "email",
		"password", "phone", "is_shop_owner",
		"created_at", "updated_at",
	}).AddRow(
		1, "John", "Doe", "john@example.com",
		"hashed-password", "01700000000", true,
		now, now,
	)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM users WHERE email = $1`,
	)).
		WithArgs("john@example.com").
		WillReturnRows(rows)

	user, err := repo.GetByEmail("john@example.com")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != "john@example.com" {
		t.Errorf("unexpected email: %s", user.Email)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUserRepository_GetByEmail_Error(t *testing.T) {
	repo, mock, cleanup := setupUserRepository(t)
	defer cleanup()

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM users WHERE email = $1`,
	)).
		WithArgs("john@example.com").
		WillReturnError(sqlmock.ErrCancelled)

	user, err := repo.GetByEmail("john@example.com")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if user != nil {
		t.Errorf("expected nil user, got %+v", user)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
