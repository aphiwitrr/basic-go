package repo

import (
	"database/sql"

	"basicgo/internal/model"
)

func CreateUser(db *sql.DB, req model.CreateUserRequest, passwordHash string) (model.User, error) {
	res, err := db.Exec(`INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`, req.Username, req.Email, passwordHash)
	if err != nil {
		return model.User{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.User{}, err
	}

	return GetUserByID(db, id)
}

func ListUsers(db *sql.DB) ([]model.User, error) {
	rows, err := db.Query(`SELECT id, username, email, created_at FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func GetUserByID(db *sql.DB, id int64) (model.User, error) {
	var u model.User
	row := db.QueryRow(`SELECT id, username, email, created_at FROM users WHERE id = ?`, id)
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt); err != nil {
		return model.User{}, err
	}
	return u, nil
}

func GetUserPasswordHash(db *sql.DB, username string) (int64, string, error) {
	var id int64
	var hash string
	row := db.QueryRow(`SELECT id, password_hash FROM users WHERE username = ?`, username)
	if err := row.Scan(&id, &hash); err != nil {
		return 0, "", err
	}
	return id, hash, nil
}

func UpdateUser(db *sql.DB, id int64, req model.UpdateUserRequest, passwordHash string) (model.User, error) {
	user, err := GetUserByID(db, id)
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
		_, err = db.Exec(`UPDATE users SET username=?, email=?, password_hash=? WHERE id=?`, user.Username, user.Email, passwordHash, id)
	} else {
		_, err = db.Exec(`UPDATE users SET username=?, email=? WHERE id=?`, user.Username, user.Email, id)
	}
	if err != nil {
		return model.User{}, err
	}

	return GetUserByID(db, id)
}

func DeleteUser(db *sql.DB, id int64) error {
	res, err := db.Exec(`DELETE FROM users WHERE id=?`, id)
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
