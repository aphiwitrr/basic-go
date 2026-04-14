package repo

import (
	"basicgo/internal/model"
	"fmt"

	"github.com/jmoiron/sqlx"
)

const (
	queryInsertReceipt     = `INSERT INTO receipts (branch_id, customer_id, employee_id, total_price, discount, net_price, received_money, change_money, tax_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	queryInsertReceiptItem = `INSERT INTO receipt_items (receipt_id, product_id, category, sweet, quantity, price, total_price) VALUES (?, ?, ?, ?, ?, ?)`
	querySelectReceiptsAll = `SELECT * FROM receipts ORDER BY id ASC`
	querySelectReceiptByID = `SELECT * FROM receipts WHERE id = ?`
	queryUpdateReceipt     = `UPDATE receipts SET user_id=?, total_amount=?, created_at=? WHERE id=?`
	queryDeleteReceipt     = `DELETE FROM receipts WHERE id=?`
)

type ReceiptRepository interface {
	CreateReceipt(req model.CreateReceiptRequest) (model.Receipt, error)
	// ListReceipts() ([]model.Receipt, error)
	GetReceiptByID(id int64) (model.Receipt, error)
	// UpdateReceipt(id int64, req model.UpdateReceiptRequest) (model.Receipt, error)
	// DeleteReceipt(id int64) error
}

type receiptRepo struct {
	db *sqlx.DB
}

func NewReceiptRepository(db *sqlx.DB) ReceiptRepository {
	return &receiptRepo{db: db}
}

func (r *receiptRepo) CreateReceipt(req model.CreateReceiptRequest) (model.Receipt, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return model.Receipt{}, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(queryInsertReceipt, req.BranchID, req.CustomerID, req.EmployeeID, req.TotalPrice, req.Discount, req.NetPrice, req.ReceivedMoney, req.ChangeMoney, req.TAXID)
	if err != nil {
		return model.Receipt{}, err
	}
	receiptID, err := res.LastInsertId()
	fmt.Println(receiptID)
	if err != nil {
		return model.Receipt{}, err
	}

	for _, item := range req.ReceiptItems {
		_, err := tx.Exec(queryInsertReceiptItem, receiptID, item.ProductID, item.Sweet, item.Quantity, item.Price, item.TotalPrice)
		if err != nil {
			return model.Receipt{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Receipt{}, err
	}

	return r.GetReceiptByID(receiptID)
}

func (r *receiptRepo) GetReceiptByID(id int64) (model.Receipt, error) {
	var p model.Receipt
	err := r.db.Get(&p, querySelectReceiptByID, id)
	if err != nil {
		return p, err
	}
	return p, nil
}
