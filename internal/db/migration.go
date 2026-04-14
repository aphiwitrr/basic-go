package db

import (
	"github.com/jmoiron/sqlx"
)

// Migrate runs our embedded schemas
// In a real production app, consider using golang-migrate/migrate
// to run versioned .up.sql and .down.sql files automatically.
func Migrate(db *sqlx.DB) error {
	userStmt := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) NOT NULL UNIQUE,
		email VARCHAR(100) NOT NULL UNIQUE,
		password_hash VARCHAR(100) NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	productStmt := `
	CREATE TABLE IF NOT EXISTS products (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		category VARCHAR(50) NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	typeStmt := `
	CREATE TABLE IF NOT EXISTS types (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(50) NOT NULL UNIQUE,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	productTypesStmt := `
	CREATE TABLE IF NOT EXISTS product_types (
		product_id BIGINT NOT NULL,
		type_id BIGINT NOT NULL,
		PRIMARY KEY (product_id, type_id),
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
		FOREIGN KEY (type_id) REFERENCES types(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	receiptStmt := `
	CREATE TABLE IF NOT EXISTS receipts (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		branch_id BIGINT NOT NULL,
		customer_id BIGINT NOT NULL,
		employee_id BIGINT NOT NULL,
		total_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		discount DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		net_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		received_money DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		change_money DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		tax_id  VARCHAR(13) NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	receiptItemStmt := `
	CREATE TABLE IF NOT EXISTS receipt_items (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		receipt_id BIGINT NOT NULL,
		product_id BIGINT NOT NULL,
		sweet VARCHAR(50) NOT NULL DEFAULT '',
		quantity INT NOT NULL DEFAULT 0,
		price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		total_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (receipt_id) REFERENCES receipts(id) ON DELETE CASCADE,
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`
	creates := []string{userStmt, typeStmt, productStmt, productTypesStmt, receiptStmt, receiptItemStmt}
	for _, q := range creates {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}

	return nil
}
