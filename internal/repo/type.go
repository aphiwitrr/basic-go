package repo

import (
	"database/sql"

	"basicgo/internal/model"

	"github.com/jmoiron/sqlx"
)

const (
	tableTypes         = "types"
	queryInsertType    = `INSERT INTO ` + tableTypes + ` (name) VALUES (?)`
	querySelectAllType = `SELECT * FROM ` + tableTypes + ` ORDER BY id ASC`
	querySelectType    = `SELECT * FROM ` + tableTypes + ` WHERE id = ?`
	queryUpdateType    = `UPDATE ` + tableTypes + ` SET name=? WHERE id=?`
	queryDeleteType    = `DELETE FROM ` + tableTypes + ` WHERE id=?`
)

type TypeRepository interface {
	CreateType(req model.CreateProductTypeRequest) (model.ProductType, error)
	ListTypes() ([]model.ProductType, error)
	GetTypeByID(id int64) (model.ProductType, error)
	UpdateType(id int64, req model.UpdateProductTypeRequest) (model.ProductType, error)
	DeleteType(id int64) error
}

type typeRepo struct {
	db *sqlx.DB
}

func NewTypeRepository(db *sqlx.DB) TypeRepository {
	return &typeRepo{db: db}
}

func (r *typeRepo) CreateType(req model.CreateProductTypeRequest) (model.ProductType, error) {
	res, err := r.db.Exec(queryInsertType, req.Name)
	if err != nil {
		return model.ProductType{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.ProductType{}, err
	}

	return r.GetTypeByID(id)
}

func (r *typeRepo) ListTypes() ([]model.ProductType, error) {
	types := []model.ProductType{}
	err := r.db.Select(&types, querySelectAllType)
	return types, err
}

func (r *typeRepo) GetTypeByID(id int64) (model.ProductType, error) {
	var t model.ProductType
	err := r.db.Get(&t, querySelectType, id)
	return t, err
}

func (r *typeRepo) UpdateType(id int64, req model.UpdateProductTypeRequest) (model.ProductType, error) {
	t, err := r.GetTypeByID(id)
	if err != nil {
		return model.ProductType{}, err
	}
	if req.Name != "" {
		t.Name = req.Name
	}
	_, err = r.db.Exec(queryUpdateType, t.Name, id)
	if err != nil {
		return model.ProductType{}, err
	}
	return r.GetTypeByID(id)
}

func (r *typeRepo) DeleteType(id int64) error {
	res, err := r.db.Exec(queryDeleteType, id)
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
