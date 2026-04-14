package model

import "time"

type Receipt struct {
	ID            int64     `json:"id" db:"id"`
	BranchID      int64     `json:"branch_id" db:"branch_id"`
	CustomerID    int64     `json:"customer_id" db:"customer_id"`
	EmployeeID    int64     `json:"employee_id" db:"employee_id"`
	TotalPrice    float64   `json:"total_price" db:"total_price"`
	Discount      float64   `json:"discount" db:"discount"`
	NetPrice      float64   `json:"net_price" db:"net_price"`
	ReceivedMoney float64   `json:"received_money" db:"received_money"`
	ChangeMoney   float64   `json:"change_money" db:"change_money"`
	TAXID         string    `json:"tax_id" db:"tax_id"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type ReceiptItem struct {
	ID         int64   `json:"id" db:"id"`
	ReceiptID  int64   `json:"receipt_id" db:"receipt_id"`
	ProductID  int64   `json:"product_id" db:"product_id"`
	Category   string  `json:"category" db:"category"`
	Sweet      string  `json:"sweet" db:"sweet"`
	Quantity   int     `json:"quantity" db:"quantity"`
	Price      float64 `json:"price" db:"price"`
	TotalPrice float64 `json:"total_price" db:"total_price"`
}

type CreateReceiptRequest struct {
	BranchID      int64                      `json:"branch_id"`
	CustomerID    int64                      `json:"customer_id"`
	EmployeeID    int64                      `json:"employee_id"`
	TotalPrice    float64                    `json:"total_price"`
	Discount      float64                    `json:"discount"`
	NetPrice      float64                    `json:"net_price"`
	ReceivedMoney float64                    `json:"received_money"`
	ChangeMoney   float64                    `json:"change_money"`
	TAXID         string                     `json:"tax_id"`
	ReceiptItems  []CreateReceiptItemRequest `json:"receipt_items"`
}
type CreateReceiptItemRequest struct {
	ReceiptID  int64   `json:"receipt_id"`
	ProductID  int64   `json:"product_id"`
	Category   string  `json:"category"`
	Sweet      string  `json:"sweet"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	TotalPrice float64 `json:"total_price"`
}
type UpdateReceiptRequest struct {
	BranchID      int64                      `json:"branch_id"`
	CustomerID    int64                      `json:"customer_id"`
	EmployeeID    int64                      `json:"employee_id"`
	TotalPrice    float64                    `json:"total_price"`
	Discount      float64                    `json:"discount"`
	NetPrice      float64                    `json:"net_price"`
	ReceivedMoney float64                    `json:"received_money"`
	ChangeMoney   float64                    `json:"change_money"`
	TAXID         string                     `json:"tax_id"`
	ReceiptItems  []UpdateReceiptItemRequest `json:"receipt_items"`
}

type UpdateReceiptItemRequest struct {
	ReceiptID  int64   `json:"receipt_id"`
	ProductID  int64   `json:"product_id"`
	Category   string  `json:"category"`
	Sweet      string  `json:"sweet"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	TotalPrice float64 `json:"total_price"`
}
