package service

import (
	"errors"
	"testing"

	domain "Ecommerce/domain/product"
	"Ecommerce/dto"
)

type mockProductRepository struct {
	createErr error
	getAllErr error
	products  []domain.Product
	total     int
}

func (m *mockProductRepository) Create(p *domain.Product) error {
	if m.createErr != nil {
		return m.createErr
	}
	p.ID = 1
	return nil
}

func (m *mockProductRepository) GetByID(id uint) (*domain.Product, error) {
	return nil, nil
}

func (m *mockProductRepository) GetAll(page, limit int) ([]domain.Product, int, error) {
	if m.getAllErr != nil {
		return nil, 0, m.getAllErr
	}
	return m.products, m.total, nil
}

func (m *mockProductRepository) Update(p *domain.Product) error {
	return nil
}

func (m *mockProductRepository) Delete(id uint) error {
	return nil
}

func TestCreateProduct_Success(t *testing.T) {
	repo := &mockProductRepository{}
	svc := NewProductService(repo)

	req := &dto.CreateProductRequest{
		Name:        "Laptop",
		Description: "Gaming Laptop",
		Price:       1200,
		ImageURL:    "laptop.jpg",
	}

	got, err := svc.CreateProduct(req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.ID != 1 {
		t.Errorf("expected ID 1, got %d", got.ID)
	}
	if got.Name != req.Name {
		t.Errorf("expected name %s, got %s", req.Name, got.Name)
	}
}

func TestCreateProduct_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")
	repo := &mockProductRepository{createErr: expectedErr}
	svc := NewProductService(repo)

	req := &dto.CreateProductRequest{
		Name:     "Laptop",
		Price:    1200,
		ImageURL: "laptop.jpg",
	}

	got, err := svc.CreateProduct(req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got != nil {
		t.Errorf("expected nil response, got %+v", got)
	}
}

func TestGetAllProducts_Success(t *testing.T) {
	imageURL := "laptop.jpg"

	repo := &mockProductRepository{
		products: []domain.Product{
			{
				ID:          1,
				Name:        "Laptop",
				Description: "Gaming Laptop",
				Price:       1200,
				ImageURL:    &imageURL,
			},
		},
		total: 1,
	}

	svc := NewProductService(repo)

	got, err := svc.GetAllProducts(1, 10)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.Total != 1 {
		t.Errorf("expected total 1, got %d", got.Total)
	}

	if got.Page != 1 || got.Limit != 10 {
		t.Errorf("unexpected pagination: page=%d, limit=%d", got.Page, got.Limit)
	}

	if len(got.Products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(got.Products))
	}

	if got.Products[0].Name != "Laptop" {
		t.Errorf("expected Laptop, got %s", got.Products[0].Name)
	}

	if got.Products[0].ImageURL != imageURL {
		t.Errorf("expected image URL %s, got %s", imageURL, got.Products[0].ImageURL)
	}
}

func TestGetAllProducts_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockProductRepository{
		getAllErr: expectedErr,
	}

	svc := NewProductService(repo)

	got, err := svc.GetAllProducts(1, 10)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got != nil {
		t.Errorf("expected nil response, got %+v", got)
	}
}
