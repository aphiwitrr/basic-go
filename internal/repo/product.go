package repo

import (
	"database/sql"

	"basicgo/internal/model"
)

func CreateProduct(db *sql.DB, req model.CreateProductRequest) (model.Product, error) {
	res, err := db.Exec(
		`INSERT INTO products (name, description, price, type) VALUES (?, ?, ?, ?)`,
		req.Name, req.Description, req.Price, req.Type,
	)
	if err != nil {
		return model.Product{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.Product{}, err
	}

	return GetProductByID(db, id)
}

func ListProducts(db *sql.DB) ([]model.Product, error) {
	rows, err := db.Query(`SELECT * FROM products ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Type, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func GetProductByID(db *sql.DB, id int64) (model.Product, error) {
	var p model.Product
	row := db.QueryRow(`SELECT * FROM products WHERE id = ?`, id)
	if err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Type, &p.CreatedAt); err != nil {
		return model.Product{}, err
	}
	return p, nil
}

func UpdateProduct(db *sql.DB, id int64, req model.UpdateProductRequest) (model.Product, error) {
	product, err := GetProductByID(db, id)
	if err != nil {
		return model.Product{}, err
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Type != "" {
		product.Type = req.Type
	}
	_, err = db.Exec(`UPDATE products SET name=?, description=?, price=?, type=? WHERE id=?`, product.Name, product.Description, product.Price, product.Type, id)
	if err != nil {
		return model.Product{}, err
	}

	return GetProductByID(db, id)
}

func DeleteProduct(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM products WHERE id=?`, id)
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
