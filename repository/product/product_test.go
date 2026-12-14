package repository

import (
	"regexp"
	"testing"
	"time"

	domain "Ecommerce/domain/product"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func setupProductRepository(t *testing.T) (*productRepository, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}

	sqlxDB := sqlx.NewDb(db, "postgres")

	repo := &productRepository{db: sqlxDB}

	cleanup := func() {
		db.Close()
	}

	return repo, mock, cleanup
}

func TestProductRepository_Create(t *testing.T) {
	repo, mock, cleanup := setupProductRepository(t)
	defer cleanup()

	imageURL := "laptop.jpg"

	product := &domain.Product{
		Name:        "Laptop",
		Description: "Gaming Laptop",
		Price:       1200,
		ImageURL:    &imageURL,
	}

	mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT INTO products (name, description, price, image_url) 
              VALUES ($1, $2, $3, $4) RETURNING id`,
	)).
		WithArgs("Laptop", "Gaming Laptop", 1200.0, &imageURL).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err := repo.Create(product)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.ID != 1 {
		t.Errorf("expected ID 1, got %d", product.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetByID(t *testing.T) {
	repo, mock, cleanup := setupProductRepository(t)
	defer cleanup()

	now := time.Now()
	imageURL := "laptop.jpg"

	rows := sqlmock.NewRows([]string{
		"id", "name", "description", "price",
		"image_url", "created_at", "updated_at",
	}).AddRow(1, "Laptop", "Gaming Laptop", 1200.0, imageURL, now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, description, price, image_url, created_at, updated_at FROM products WHERE id = $1`,
	)).
		WithArgs(uint(1)).
		WillReturnRows(rows)

	got, err := repo.GetByID(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.ID != 1 {
		t.Errorf("expected ID 1, got %d", got.ID)
	}

	if got.Name != "Laptop" {
		t.Errorf("expected Laptop, got %s", got.Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_GetAll(t *testing.T) {
	repo, mock, cleanup := setupProductRepository(t)
	defer cleanup()

	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "name", "description", "price",
		"image_url", "created_at", "updated_at",
	}).AddRow(1, "Laptop", "Gaming Laptop", 1200.0, "laptop.jpg", now, now)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT id, name, description, price, image_url, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
	)).
		WithArgs(10, 0).
		WillReturnRows(rows)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT COUNT(*) FROM products",
	)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	got, total, err := repo.GetAll(1, 10)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(got) != 1 {
		t.Errorf("expected 1 product, got %d", len(got))
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Update(t *testing.T) {
	repo, mock, cleanup := setupProductRepository(t)
	defer cleanup()

	imageURL := "updated.jpg"

	product := &domain.Product{
		ID:          1,
		Name:        "Updated Laptop",
		Description: "Updated Description",
		Price:       1500,
		ImageURL:    &imageURL,
	}

	mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE products SET name=$1, description=$2, price=$3, image_url=$4, updated_at=NOW() WHERE id=$5`,
	)).
		WithArgs("Updated Laptop", "Updated Description", 1500.0, &imageURL, uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Update(product)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductRepository_Delete(t *testing.T) {
	repo, mock, cleanup := setupProductRepository(t)
	defer cleanup()

	mock.ExpectExec(regexp.QuoteMeta(
		`DELETE FROM products WHERE id = $1`,
	)).
		WithArgs(uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.Delete(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
