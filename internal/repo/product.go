package repo

import (
	"database/sql"

	"basicgo/internal/model"

	"github.com/jmoiron/sqlx"
)

const (
	tableProducts         = "products"
	queryInsertProduct    = `INSERT INTO products (name, description, price, category) VALUES (?, ?, ?, ?)`
	querySelectAll        = `SELECT * FROM products ORDER BY id ASC`
	querySelectByID       = `SELECT * FROM products WHERE id = ?`
	querySelectByTypeID   = `SELECT p.* FROM products p JOIN product_types pt ON p.id = pt.product_id WHERE pt.type_id = ?`
	querySelectByCategory = `SELECT p.* FROM products p JOIN product_types pt ON p.id = pt.product_id WHERE p.category = ?`
	queryUpdateProduct    = `UPDATE products SET name=?, description=?, price=?, category=? WHERE id=?`
	queryDeleteProduct    = `DELETE FROM products WHERE id=?`

	queryInsertProductType  = `INSERT INTO product_types (product_id, type_id) VALUES (?, ?)`
	queryDeleteProductTypes = `DELETE FROM product_types WHERE product_id=?`
	querySelectProductTypes = `SELECT t.id, t.name, t.created_at FROM types t JOIN product_types pt ON t.id = pt.type_id WHERE pt.product_id = ?`

	querySelectAllProductTypes = `SELECT pt.product_id, t.id, t.name, t.created_at FROM types t JOIN product_types pt ON t.id = pt.type_id`
)

type ProductRepository interface {
	CreateProduct(req model.CreateProductRequest) (model.Product, error)
	ListProducts() ([]model.Product, error)
	GetProductsByTypeID(typeID int64) ([]model.Product, error)
	GetProductByID(id int64) (model.Product, error)
	GetProductByCategory(category string) (model.Product, error)
	UpdateProduct(id int64, req model.UpdateProductRequest) (model.Product, error)
	DeleteProduct(id int64) error
}

type productRepo struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) ProductRepository {
	return &productRepo{db: db}
}

// productTypeMapping for joining types and assigning to products in list queries
type productTypeMapping struct {
	ProductID int64 `db:"product_id"`
	model.ProductType
}

func (r *productRepo) getProductTypes(productID int64) ([]model.ProductType, error) {
	var types []model.ProductType
	err := r.db.Select(&types, querySelectProductTypes, productID)
	return types, err
}

func (r *productRepo) CreateProduct(req model.CreateProductRequest) (model.Product, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return model.Product{}, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(queryInsertProduct, req.Name, req.Description, req.Price, req.Category)
	if err != nil {
		return model.Product{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.Product{}, err
	}

	if req.TypeIDs != nil {
		for _, typeID := range req.TypeIDs {
			if _, err := tx.Exec(queryInsertProductType, id, typeID); err != nil {
				return model.Product{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Product{}, err
	}

	return r.GetProductByID(id)
}

func (r *productRepo) ListProducts() ([]model.Product, error) {
	products := []model.Product{}
	err := r.db.Select(&products, querySelectAll)
	if err != nil {
		return nil, err
	}

	var mappings []productTypeMapping
	if err := r.db.Select(&mappings, querySelectAllProductTypes); err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	typeMap := make(map[int64][]model.ProductType)
	for _, m := range mappings {
		typeMap[m.ProductID] = append(typeMap[m.ProductID], m.ProductType)
	}

	for i, p := range products {
		if t, ok := typeMap[p.ID]; ok {
			products[i].Types = t
		} else {
			products[i].Types = []model.ProductType{}
		}
	}

	return products, nil
}

func (r *productRepo) GetProductsByTypeID(typeID int64) ([]model.Product, error) {
	products := []model.Product{}
	err := r.db.Select(&products, querySelectByTypeID, typeID)
	if err != nil {
		return nil, err
	}

	if len(products) == 0 {
		return products, nil
	}

	// We need to fetch types for exactly these products to populate the .Types slice
	var mappings []productTypeMapping
	if err := r.db.Select(&mappings, querySelectAllProductTypes); err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	typeMap := make(map[int64][]model.ProductType)
	for _, m := range mappings {
		typeMap[m.ProductID] = append(typeMap[m.ProductID], m.ProductType)
	}

	for i, p := range products {
		if t, ok := typeMap[p.ID]; ok {
			products[i].Types = t
		} else {
			products[i].Types = []model.ProductType{}
		}
	}

	return products, nil
}

func (r *productRepo) GetProductByCategory(category string) (model.Product, error) {
	var p model.Product
	err := r.db.Get(&p, querySelectByCategory, category)
	if err != nil {
		return p, err
	}

	types, err := r.getProductTypes(p.ID)
	if err != nil && err != sql.ErrNoRows {
		return p, err
	}
	if types == nil {
		types = []model.ProductType{}
	}
	p.Types = types

	return p, nil
}

func (r *productRepo) GetProductByID(id int64) (model.Product, error) {
	var p model.Product
	err := r.db.Get(&p, querySelectByID, id)
	if err != nil {
		return p, err
	}

	types, err := r.getProductTypes(id)
	if err != nil && err != sql.ErrNoRows {
		return p, err
	}
	if types == nil {
		types = []model.ProductType{}
	}
	p.Types = types

	return p, nil
}

func (r *productRepo) UpdateProduct(id int64, req model.UpdateProductRequest) (model.Product, error) {
	p, err := r.GetProductByID(id)
	if err != nil {
		return model.Product{}, err
	}

	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Category != "" {
		p.Category = req.Category
	}

	tx, err := r.db.Beginx()
	if err != nil {
		return model.Product{}, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(queryUpdateProduct, p.Name, p.Description, p.Price, p.Category, id)
	if err != nil {
		return model.Product{}, err
	}

	// Overwrite types if provided
	if req.TypeIDs != nil {
		if _, err := tx.Exec(queryDeleteProductTypes, id); err != nil {
			return model.Product{}, err
		}
		for _, typeID := range req.TypeIDs {
			if _, err := tx.Exec(queryInsertProductType, id, typeID); err != nil {
				return model.Product{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Product{}, err
	}

	return r.GetProductByID(id)
}

func (r *productRepo) DeleteProduct(id int64) error {
	res, err := r.db.Exec(queryDeleteProduct, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
