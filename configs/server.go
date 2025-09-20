package configs

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/routes"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

func SetupServer(db *gorm.DB) *fiber.App {
    app := fiber.New()
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Hello, KSF Management Backend!")
    })

    // Auth (User Authentication)
    authRepo := repository.NewUserRepository(db)
    authService := services.NewAuthService(authRepo)
    authHandler := handlers.NewAuthHandler(authService)
    routes.AuthRoutes(app, authHandler)
    routes.UserRoutes(app, authHandler)

    // Faculties
    facultiesRepo := &repository.FacultiesRepository{DB: db}
    facultiesService := &services.FacultiesService{Repo: facultiesRepo}
    facultiesHandler := &handlers.FacultiesHandler{Service: facultiesService}
    routes.FacultiesRoutes(app, facultiesHandler)
    
    // Departments
    departmentsRepo := &repository.DepartmentRepository{DB: db}
    departmentsService := &services.DepartmentService{Repo: departmentsRepo}
    departmentsHandler := &handlers.DepartmentsHandler{Service: departmentsService}
    routes.DepartmentsRoutes(app, departmentsHandler)

    // Stores
    storeRepo := &repository.StoreRepository{DB: db}
    storeService := &services.StoreService{Repo: storeRepo}
    storeHandler := &handlers.StoreHandler{Service: storeService}
    routes.StoreRoutes(app, storeHandler)

    return app
}