package repo

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type Product struct {
	ID          int     `json:"id" db:"id"`
	Title       string  `json:"title" db:"title"`
	Description string  `json:"description" db:"description"`
	Image       string  `json:"image" db:"image"`
	Price       float32 `json:"price" db:"price"`
}

type ProductRepo interface {
	Create(p Product) (*Product, error)
	Get(productId int) (*Product, error)
	List() ([]*Product, error)
	Delete(proId int) error
	DeleteAll() error
	Update(p Product) (*Product, error)
	UpdatePatch(p Product) (*Product, error)
}

type productRepo struct {
	dbCon *sqlx.DB
}

func NewProductRepo(dbCon *sqlx.DB) ProductRepo {
	repo := &productRepo{
		dbCon: dbCon,
	}
	return repo
}

func (r *productRepo) Create(p Product) (*Product, error) {
	// Added 'image' to INSERT fields
	query := `
		INSERT INTO products (title, description, image, price)
		VALUES (:title, :description, :image, :price)
		RETURNING id`

	rows, err := r.dbCon.NamedQuery(query, p)
	if err != nil {
		fmt.Printf("[ProductRepo.Create] failed to execute query: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	var productID int
	if rows.Next() {
		err = rows.Scan(&productID)
		if err != nil {
			fmt.Printf("[ProductRepo.Create] failed to scan returning id: %v\n", err)
			return nil, err
		}
	}

	p.ID = productID
	return &p, nil
}

func (r *productRepo) Get(productId int) (*Product, error) {
	// Added 'image' to SELECT fields
	query := `
		SELECT id, title, description, image, price 
		FROM products
		WHERE id = $1`

	var p Product
	err := r.dbCon.Get(&p, query, productId)
	if err != nil {
		fmt.Printf("[ProductRepo.Get] product with id %d query failed: %v\n", productId, err)
		return nil, err
	}

	return &p, nil
}

func (r *productRepo) List() ([]*Product, error) {
	// Added 'image' to SELECT fields
	query := `
		SELECT id, title, description, image, price 
		FROM products 
		ORDER BY id ASC`

	var products []*Product
	err := r.dbCon.Select(&products, query)
	if err != nil {
		fmt.Printf("[ProductRepo.List] failed to fetch product list: %v\n", err)
		return nil, err
	}

	return products, nil
}

func (r *productRepo) Delete(proId int) error {
	query := `DELETE FROM products WHERE id = $1`

	result, err := r.dbCon.Exec(query, proId)
	if err != nil {
		fmt.Printf("[ProductRepo.Delete] query execution failed for id %d: %v\n", proId, err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		fmt.Printf("[ProductRepo.Delete] failed to check rows affected: %v\n", err)
		return err
	}

	if rowsAffected == 0 {
		err = fmt.Errorf("product with id %d not found", proId)
		fmt.Printf("[ProductRepo.Delete] error: %v\n", err)
		return err
	}

	return nil
}

func (r *productRepo) DeleteAll() error {
	query := `TRUNCATE TABLE products RESTART IDENTITY`

	_, err := r.dbCon.Exec(query)
	if err != nil {
		fmt.Printf("[ProductRepo.DeleteAll] truncate query failed: %v\n", err)
		return err
	}

	return nil
}

func (r *productRepo) Update(p Product) (*Product, error) {
	// Added 'image = :image' to PUT query
	query := `
		UPDATE products 
		SET title = :title, 
		    description = :description, 
		    image = :image, 
		    price = :price 
		WHERE id = :id`

	result, err := r.dbCon.NamedExec(query, p)
	if err != nil {
		fmt.Printf("[ProductRepo.Update] failed to execute full update query for id %d: %v\n", p.ID, err)
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		fmt.Printf("[ProductRepo.Update] failed to get rows affected for id %d: %v\n", p.ID, err)
		return nil, err
	}

	if rowsAffected == 0 {
		err = fmt.Errorf("product with id %d not found", p.ID)
		fmt.Printf("[ProductRepo.Update] error: %v\n", err)
		return nil, err
	}

	return &p, nil
}

func (r *productRepo) UpdatePatch(p Product) (*Product, error) {
	// Added CASE WHEN condition for partial 'image' update
	query := `
		UPDATE products 
		SET title = CASE WHEN :title != '' THEN :title ELSE title END,
		    description = CASE WHEN :description != '' THEN :description ELSE description END,
		    image = CASE WHEN :image != '' THEN :image ELSE image END,
		    price = CASE WHEN :price != 0 THEN :price ELSE price END
		WHERE id = :id`

	result, err := r.dbCon.NamedExec(query, p)
	if err != nil {
		fmt.Printf("[ProductRepo.UpdatePatch] failed to execute patch query for id %d: %v\n", p.ID, err)
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		fmt.Printf("[ProductRepo.UpdatePatch] failed to check rows affected for id %d: %v\n", p.ID, err)
		return nil, err
	}

	if rowsAffected == 0 {
		err = fmt.Errorf("product with id %d not found", p.ID)
		fmt.Printf("[ProductRepo.UpdatePatch] error: %v\n", err)
		return nil, err
	}

	// Fetch fresh data to return
	updatedProduct, err := r.Get(p.ID)
	if err != nil {
		fmt.Printf("[ProductRepo.UpdatePatch] product updated but failed to fetch fresh data for id %d: %v\n", p.ID, err)
		return nil, err
	}

	return updatedProduct, nil
}