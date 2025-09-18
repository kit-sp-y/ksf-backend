package configs

import (
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/routes"
)

func SetupServer(db *gorm.DB) *fiber.App {
    app := fiber.New()
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Hello, KSF Management Backend!")
    })

    facultiesRepo := &repository.FacultiesRepository{DB: db}
    facultiesService := &services.FacultiesService{Repo: facultiesRepo}
    facultiesHandler := &handlers.FacultiesHandler{Service: facultiesService}

    authRepo := &repository.UserRepository{DB: db}
    authService := &services.AuthService{Repo: authRepo}
    authHandler := &handlers.AuthHandler{Service: authService}

    routes.RegisterFacultiesRoutes(app, facultiesHandler)

    routes.UserLoginRoutes(app, authHandler)

    return app
}