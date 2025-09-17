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

    //Register Auth
    authRepo := repository.NewRepository(db)
    authService := services.NewService(authRepo)
    authHandler := handlers.NewAuthHandler(authService)
    routes.RegisterAuthRoutes(app, authHandler)

    // Faculties
    facultiesRepo := &repository.FacultiesRepository{DB: db}
    facultiesService := &services.FacultiesService{Repo: facultiesRepo}
    facultiesHandler := &handlers.FacultiesHandler{Service: facultiesService}
    routes.FacultiesRoutes(app, facultiesHandler)

    authRepo := &repository.UserRepository{DB: db}
    authService := &services.AuthService{Repo: authRepo}
    authHandler := &handlers.AuthHandler{Service: authService}
    routes.UserLoginRoutes(app, authHandler)
    
    // Departments
    departmentsRepo := &repository.DepartmentRepository{DB: db}
    departmentsService := &services.DepartmentService{Repo: departmentsRepo}
    departmentsHandler := &handlers.DepartmentsHandler{Service: departmentsService}
    routes.DepartmentsRoutes(app, departmentsHandler)

    

    return app
}