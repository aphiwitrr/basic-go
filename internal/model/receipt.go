package model

import "time"

type Receipt struct {
	ID            int64     `json:"id"`
	ReceiptItemID []int64   `json:"receipt_item_id"`
	BranchID      int64     `json:"branch_id"`
	CustomerID    int64     `json:"customer_id"`
	EmployeeID    int64     `json:"employee_id"`
	TotalPrice    float64   `json:"total_price"`
	Discount      float64   `json:"discount"`
	ReceivedMoney float64   `json:"received_money"`
	NetPrice      float64   `json:"net_price"`
	ChangeMoney   float64   `json:"change_money"`
	TAXID         int64     `json:"tax_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateReceiptRequest struct {
	ReceiptItemID []int64 `json:"receipt_item_id"`
	BranchID      int64   `json:"branch_id"`
	CustomerID    int64   `json:"customer_id"`
	EmployeeID    int64   `json:"employee_id"`
	TotalPrice    float64 `json:"total_price"`
	Discount      float64 `json:"discount"`
	ReceivedMoney float64 `json:"received_money"`
	NetPrice      float64 `json:"net_price"`
	ChangeMoney   float64 `json:"change_money"`
	TAXID         int64   `json:"tax_id"`
}

type UpdateReceiptRequest struct {
	ReceiptItemID []int64 `json:"receipt_item_id"`
	BranchID      int64   `json:"branch_id"`
	CustomerID    int64   `json:"customer_id"`
	EmployeeID    int64   `json:"employee_id"`
	TotalPrice    float64 `json:"total_price"`
	Discount      float64 `json:"discount"`
	ReceivedMoney float64 `json:"received_money"`
	NetPrice      float64 `json:"net_price"`
	ChangeMoney   float64 `json:"change_money"`
	TAXID         int64   `json:"tax_id"`
}
