package db

import (
	"github.com/jmoiron/sqlx"
)

// Migrate runs our embedded schemas
// In a real production app, consider using golang-migrate/migrate
// to run versioned .up.sql and .down.sql files automatically.
func Migrate(db *sqlx.DB) error {
	// Drop old tables to handle schema changes gracefully for dev
	drops := []string{
		`DROP TABLE IF EXISTS product_types;`,
		`DROP TABLE IF EXISTS products;`,
		`DROP TABLE IF EXISTS types;`,
		`DROP TABLE IF EXISTS users;`,
	}
	for _, q := range drops {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}

	userStmt := `
	CREATE TABLE users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) NOT NULL UNIQUE,
		email VARCHAR(100) NOT NULL UNIQUE,
		password_hash VARCHAR(100) NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	productStmt := `
	CREATE TABLE products (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		category VARCHAR(50) NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	typeStmt := `
	CREATE TABLE types (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(50) NOT NULL UNIQUE,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	productTypesStmt := `
	CREATE TABLE product_types (
		product_id BIGINT NOT NULL,
		type_id BIGINT NOT NULL,
		PRIMARY KEY (product_id, type_id),
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
		FOREIGN KEY (type_id) REFERENCES types(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	creates := []string{userStmt, typeStmt, productStmt, productTypesStmt}
	for _, q := range creates {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}

	return nil
}
