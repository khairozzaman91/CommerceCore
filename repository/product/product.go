package repository

import (
	domain "Ecommerce/domain/product"

	"github.com/jmoiron/sqlx"
)

type ProductRepository interface {
	Create(product *domain.Product) error
	GetByID(id uint) (*domain.Product, error)
	GetAll(page, limit int) ([]domain.Product, int, error)
	Update(product *domain.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *domain.Product) error {
	query := `INSERT INTO products (name, description, price, image_url) 
              VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRow(query,
		product.Name,
		product.Description,
		product.Price,
		product.ImageURL,
	).Scan(&product.ID)
}

func (r *productRepository) GetByID(id uint) (*domain.Product, error) {
	product := &domain.Product{}
	query := `SELECT id, name, description, price, image_url, created_at, updated_at FROM products WHERE id = $1`
	err := r.db.Get(product, query, id)
	return product, err
}

func (r *productRepository) GetAll(page, limit int) ([]domain.Product, int, error) {
	var products []domain.Product
	query := `SELECT id, name, description, price, image_url, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	err := r.db.Select(&products, query, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}

	var total int
	r.db.Get(&total, "SELECT COUNT(*) FROM products")

	return products, total, nil
}

func (r *productRepository) Update(product *domain.Product) error {
	query := `UPDATE products SET name=$1, description=$2, price=$3, image_url=$4, updated_at=NOW() WHERE id=$5`
	_, err := r.db.Exec(query,
		product.Name,
		product.Description,
		product.Price,
		product.ImageURL,
		product.ID,
	)
	return err
}

func (r *productRepository) Delete(id uint) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
