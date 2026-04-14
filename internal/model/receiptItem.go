package model

type ReceiptItem struct {
	ID         int64   `json:"id"`
	ProductID  int64   `json:"product_id"`
	Category   string  `json:"category"`
	Sweet      string  `json:"sweet"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	TotalPrice float64 `json:"total_price"`
}

type CreateReceiptItemRequest struct {
	ProductID  int64   `json:"product_id"`
	Category   string  `json:"category"`
	Sweet      string  `json:"sweet"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	TotalPrice float64 `json:"total_price"`
}

type UpdateReceiptItemRequest struct {
	ProductID  int64   `json:"product_id"`
	Category   string  `json:"category"`
	Sweet      string  `json:"sweet"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
	TotalPrice float64 `json:"total_price"`
}
