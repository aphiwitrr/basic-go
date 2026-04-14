package main

import (
	"fmt"
	"os"

	"basicgo/internal/db"
	"basicgo/internal/handlers"

	"github.com/gofiber/fiber/v2"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true"
	}

	database, err := db.Open(dsn)
	if err != nil {
		panic(fmt.Sprintf("cannot open database: %v", err))
	}
	defer database.Close()

	if err = database.Ping(); err != nil {
		panic(fmt.Sprintf("cannot connect to database: %v", err))
	}

	if err = db.Migrate(database); err != nil {
		panic(fmt.Sprintf("cannot migrate database: %v", err))
	}

	app := fiber.New()
	handlers.SetupRoutes(app, database)

	app.Listen(":8080")
}
