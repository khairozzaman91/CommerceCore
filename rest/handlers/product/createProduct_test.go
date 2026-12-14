package product

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"Ecommerce/dto"
)

type mockProductService struct {
	createResponse *dto.ProductResponse
	createErr      error
}

func (m *mockProductService) CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	return m.createResponse, m.createErr
}

func (m *mockProductService) GetAllProducts(page, limit int) (*dto.ProductListResponse, error) {
	return nil, nil
}

func (m *mockProductService) GetProductByID(id uint) (*dto.ProductResponse, error) {
	return nil, nil
}

func (m *mockProductService) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	return nil, nil
}

func (m *mockProductService) DeleteProduct(id uint) error {
	return nil
}

func TestCreateProduct_Success(t *testing.T) {
	svc := &mockProductService{
		createResponse: &dto.ProductResponse{
			ID:   1,
			Name: "Laptop",
		},
	}

	handler := NewProductHandler(svc)

	body := `{"name":"Laptop","description":"Gaming Laptop","price":1200,"image_url":"laptop.jpg"}`

	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.CreateProduct(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestCreateProduct_InvalidJSON(t *testing.T) {
	handler := NewProductHandler(&mockProductService{})

	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader("{invalid json"))
	rec := httptest.NewRecorder()

	handler.CreateProduct(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateProduct_ServiceError(t *testing.T) {
	svc := &mockProductService{
		createErr: errors.New("database error"),
	}

	handler := NewProductHandler(svc)

	body := `{"name":"Laptop","description":"Gaming Laptop","price":1200,"image_url":"laptop.jpg"}`

	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.CreateProduct(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
