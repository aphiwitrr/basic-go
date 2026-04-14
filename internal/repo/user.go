package repo

import (
	"database/sql"

	"basicgo/internal/model"

	"github.com/jmoiron/sqlx"
)

const (
	queryInsertUser    = `INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`
	querySelectAllUser = `SELECT id, username, email, password_hash, created_at FROM users ORDER BY id ASC`
	querySelectUser    = `SELECT id, username, email, password_hash, created_at FROM users WHERE id = ?`
	querySelectUserPw  = `SELECT id, password_hash FROM users WHERE username = ?`
	queryUpdateUserPw  = `UPDATE users SET username=?, email=?, password_hash=? WHERE id=?`
	queryUpdateUser    = `UPDATE users SET username=?, email=? WHERE id=?`
	queryDeleteUser    = `DELETE FROM users WHERE id=?`
)

type UserRepository interface {
	CreateUser(req model.CreateUserRequest, passwordHash string) (model.User, error)
	ListUsers() ([]model.User, error)
	GetUserByID(id int64) (model.User, error)
	GetUserPasswordHash(username string) (int64, string, error)
	UpdateUser(id int64, req model.UpdateUserRequest, passwordHash string) (model.User, error)
	DeleteUser(id int64) error
}

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) CreateUser(req model.CreateUserRequest, passwordHash string) (model.User, error) {
	res, err := r.db.Exec(queryInsertUser, req.Username, req.Email, passwordHash)
	if err != nil {
		return model.User{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, err
	}

	return r.GetUserByID(id)
}

func (r *userRepo) ListUsers() ([]model.User, error) {
	users := []model.User{}
	err := r.db.Select(&users, querySelectAllUser)
	return users, err
}

func (r *userRepo) GetUserByID(id int64) (model.User, error) {
	var u model.User
	err := r.db.Get(&u, querySelectUser, id)
	return u, err
}

func (r *userRepo) GetUserPasswordHash(username string) (int64, string, error) {
	var u model.User
	err := r.db.Get(&u, querySelectUserPw, username)
	return u.ID, u.PasswordHash, err
}

func (r *userRepo) UpdateUser(id int64, req model.UpdateUserRequest, passwordHash string) (model.User, error) {
	user, err := r.GetUserByID(id)
	if err != nil {
		return model.User{}, err
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	if req.Password != "" {
		_, err = r.db.Exec(queryUpdateUserPw, user.Username, user.Email, passwordHash, id)
	} else {
		_, err = r.db.Exec(queryUpdateUser, user.Username, user.Email, id)
	}
	if err != nil {
		return model.User{}, err
	}

	return r.GetUserByID(id)
}

func (r *userRepo) DeleteUser(id int64) error {
	res, err := r.db.Exec(queryDeleteUser, id)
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
