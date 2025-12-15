package routes

import (
	"database/sql"

	"github.com/example/user-api/internal/handler"
	"github.com/example/user-api/internal/middleware"
	"github.com/example/user-api/internal/repository"
	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, db *sql.DB) {
	repo := repository.New(db)
	userHandler := handler.New(repo)

	app.Use(middleware.RequestID)
	app.Use(middleware.Logger)

	api := app.Group("/users")
	{
		api.Post("", userHandler.CreateUser)
		api.Get("/:id", userHandler.GetUser)
		api.Get("", userHandler.ListUsers)
		api.Put("/:id", userHandler.UpdateUser)
		api.Delete("/:id", userHandler.DeleteUser)
	}
}
