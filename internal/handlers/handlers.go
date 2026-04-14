package handlers

import (
	"database/sql"
	"strconv"

	"basicgo/internal/auth"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	db *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func parseIDParam(param string) (int64, error) {
	return strconv.ParseInt(param, 10, 64)
}

func SetupRoutes(app *fiber.App, db *sql.DB) {
	h := New(db)

	app.Post("/users", h.CreateUser)
	app.Post("/login", h.Login)

	authGroup := app.Group("/")
	authGroup.Use(auth.AuthMiddleware())

	authGroup.Get("/users", h.ListUsers)
	authGroup.Get("/users/:id", h.GetUser)
	authGroup.Put("/users/:id", h.UpdateUser)
	authGroup.Delete("/users/:id", h.DeleteUser)

	authGroup.Post("/products", h.CreateProduct)
	authGroup.Get("/products", h.ListProducts)
	authGroup.Get("/products/:id", h.GetProduct)
	authGroup.Put("/products/:id", h.UpdateProduct)
	authGroup.Delete("/products/:id", h.DeleteProduct)

	authGroup.Post("/logout", h.Logout)
}
