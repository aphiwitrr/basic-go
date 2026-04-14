package model

import "time"

// Product Model & Response DTO
type Product struct {
	ID          int64         `json:"id" db:"id"`
	Name        string        `json:"name" db:"name"`
	Description string        `json:"description" db:"description"`
	Price       float64       `json:"price" db:"price"`
	Types       []ProductType `json:"types"`
	Category    string        `json:"category" db:"category"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	TypeIDs     []int64 `json:"types" validate:"required"`
	Category    string  `json:"category"`
}

type UpdateProductRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       *float64 `json:"price" validate:"omitempty,gt=0"`
	TypeIDs     []int64  `json:"types"`
	Category    string   `json:"category"`
}

type ProductType struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateProductTypeRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdateProductTypeRequest struct {
	Name string `json:"name"`
}
