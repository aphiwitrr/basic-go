package handlers

import (
	"strconv"

	"basicgo/internal/auth"
	"basicgo/internal/repo"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
)

type Handler struct {
	userRepo    repo.UserRepository
	productRepo repo.ProductRepository
	typeRepo    repo.TypeRepository
	receiptRepo repo.ReceiptRepository
	validator   *validator.Validate
}

func New(db *sqlx.DB) *Handler {
	return &Handler{
		userRepo:    repo.NewUserRepository(db),
		productRepo: repo.NewProductRepository(db),
		typeRepo:    repo.NewTypeRepository(db),
		receiptRepo: repo.NewReceiptRepository(db),
		validator:   validator.New(),
	}
}

func parseIDParam(param string) (int64, error) {
	return strconv.ParseInt(param, 10, 64)
}

func SetupRoutes(app *fiber.App, db *sqlx.DB) {
	h := New(db)

	app.Post("/users", h.CreateUser)
	app.Post("/login", h.Login)

	app.Post("/products", h.CreateProduct)
	app.Get("/products", h.ListProducts)
	app.Get("/products/type/:id", h.GetProductsByTypeID)
	app.Get("/products/category/:category", h.GetProductByCategory)
	app.Get("/products/:id", h.GetProduct)
	app.Put("/products/:id", h.UpdateProduct)
	app.Delete("/products/:id", h.DeleteProduct)

	app.Post("/types", h.CreateType)
	app.Get("/types", h.ListTypes)
	app.Get("/types/:id", h.GetType)
	app.Put("/types/:id", h.UpdateType)
	app.Delete("/types/:id", h.DeleteType)

	app.Post("/receipts", h.CreateReceipt)
	// app.Get("/receipts", h.ListReceipts)
	app.Get("/receipts/:id", h.GetReceipt)
	// app.Put("/receipts/:id", h.UpdateReceipt)
	// app.Delete("/receipts/:id", h.DeleteReceipt)

	authGroup := app.Group("/")
	authGroup.Use(auth.AuthMiddleware())

	authGroup.Get("/users", h.ListUsers)
	authGroup.Get("/users/:id", h.GetUser)
	authGroup.Put("/users/:id", h.UpdateUser)
	authGroup.Delete("/users/:id", h.DeleteUser)

	authGroup.Post("/logout", h.Logout)
}
