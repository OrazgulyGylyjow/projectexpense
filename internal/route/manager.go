package route

import (
	"context"

	"projectexpensive4/internal/handler"
	"projectexpensive4/internal/repository"
	"projectexpensive4/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Init(ctx *context.Context, app *fiber.App, dbPool *pgxpool.Pool) {

	expenseRepo := repository.NewExpenseRepository(ctx, dbPool)
	expenseService := service.NewExpenseService(expenseRepo)
	expenseHandler := handler.NewExpenseHandler(expenseService)

	userGroup := app.Group("/users")
	authGroup := app.Group("/auth")
	categoryGroup := app.Group("/categories")
	reportGroup := app.Group("/reports")

	initUserRoutes(userGroup, expenseHandler)
	initAuthRoutes(authGroup, expenseHandler)
	initCategoryRoutes(categoryGroup, expenseHandler)
	initReportRoutes(reportGroup, expenseHandler)
}

func initUserRoutes(r fiber.Router, h *handler.ExpenseHandler) {
	r.Post("", h.CreateUserHandler)
	r.Get("", h.GetUserHandler)
	r.Put("/:id", h.UpdateUserHandler)
	r.Delete("/:id", h.DeleteUserHandler)
}

func initAuthRoutes(r fiber.Router, h *handler.ExpenseHandler) {
	r.Post("/login", h.LoginUserHandler)
	r.Post("/refresh-token", h.UserRefreshToken)
}

func initCategoryRoutes(r fiber.Router, h *handler.ExpenseHandler) {
	r.Get("", h.GetCategoriesHandler)
	r.Get("/:id", h.GetCategoriesByIdHandler)
	r.Post("", h.CreateCategoriesHandler)
	r.Put("/:id", h.UpdateCategoriesHandler)
	r.Delete("/:id", h.DeleteCategoriesHandler)
}

func initReportRoutes(r fiber.Router, h *handler.ExpenseHandler) {
	r.Get("", h.GetReportsHandler)
}
