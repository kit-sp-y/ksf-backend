package configs

import (
	"os"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/routes"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/gorm"
)

func CreateBoothService(db *gorm.DB) *services.BoothService {
	storeRepo := repository.NewStoreRepository(db)
	boothRepo := repository.NewBoothRepository(db)
	userRepo := repository.NewUserRepository(db)

	notiRepo := repository.NewNotiRepository(db)
	notificationService := services.NewNotificationService(notiRepo)
	storeService := services.NewStoreService(storeRepo, notificationService, nil)
	userService := services.NewUserService(userRepo, notificationService, storeService)
	return services.NewBoothService(boothRepo, storeRepo, notificationService, userService)
}
func SetupServer(db *gorm.DB) *fiber.App {
	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     getAllowedOrigins(),
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With",
		AllowCredentials: true,
		ExposeHeaders:    "Content-Length",
		MaxAge:           86400,
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, KSF Management Backend!")
	})

	// Auth (User Authentication)
	authRepo := repository.NewUserRepository(db)
	tokenBlacklistRepo := repository.NewTokenBlacklistRepository(db)

	notiRepo := repository.NewNotiRepository(db)
	notificationService := services.NewNotificationService(notiRepo)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	routes.NotificationRoutes(app, notificationHandler)

	authService := services.NewAuthService(authRepo, tokenBlacklistRepo, notificationService)
	authHandler := handlers.NewAuthHandler(authService)

	// Initialize auth middleware with blacklist repository
	middleware.InitializeAuthMiddleware(tokenBlacklistRepo)

	routes.AuthRoutes(app, authHandler)

	// User
	userRepo := repository.NewUserRepository(db)
	// สร้าง storeRepo และ storeService ก่อน userService เพื่อแก้ dependency
	storeRepo := repository.NewStoreRepository(db)
	storeService := services.NewStoreService(storeRepo, notificationService, nil)
	userService := services.NewUserService(userRepo, notificationService, storeService)
	userHandler := &handlers.UserHandler{Service: userService}
	routes.UserRoutes(app, userHandler)

	// Faculties
	facultiesRepo := repository.NewFacultiesRepository(db)
	facultiesService := services.NewFacultiesService(facultiesRepo)
	facultiesHandler := handlers.NewFacultiesHandler(facultiesService)
	routes.FacultiesRoutes(app, facultiesHandler)

	// Departments
	departmentsRepo := repository.NewDepartmentRepository(db)
	departmentsService := services.NewDepartmentService(departmentsRepo, facultiesRepo)
	departmentsHandler := handlers.NewDepartmentHandler(departmentsService)
	routes.DepartmentsRoutes(app, departmentsHandler)

	// Stores
	// อัพเดต storeService ให้ใช้ userService ที่สร้างแล้ว
	storeService.UserService = userService
	storeHandler := handlers.NewStoreHandler(storeService)
	routes.StoreRoutes(app, storeHandler)

	// Products
	productRepo := &repository.ProductRepository{DB: db}
	productService := &services.ProductService{Repo: productRepo}
	productHandler := &handlers.ProductHandler{Service: productService}
	routes.ProductRoutes(app, productHandler)

	productTypeRepo := repository.ProductTypeRepository{DB: db}
	productTypeService := services.NewProductTypeService(&productTypeRepo)
	productTypeHandler := handlers.NewProductTypeHandler(productTypeService)

	routes.ProductTypeRoutes(app, productTypeHandler)

	storeTypeRepo := repository.StoreTypeRepository{DB: db}
	storeTypeService := services.NewStoreTypeService(&storeTypeRepo)
	storeTypeHandler := handlers.NewStoreTypeHandler(storeTypeService)
	routes.StoreTypeRoutes(app, storeTypeHandler)

	// Key Management - ใช้ Factory Pattern และ Dependency Injection
	keyRepo := repository.NewKeyRepository(db)
	keyService := services.NewKeyService(keyRepo)
	keyHandler := handlers.NewKeyHandler(keyService)

	dashboardRepo := &repository.DashboardRepository{DB: db}
	dashboardService := &services.DashboardService{Repo: dashboardRepo}
	dashboardHandler := &handlers.DashboardHandler{Service: dashboardService}
	mapRepo := repository.NewMapRepository(db)
	mapService := services.NewMapService(mapRepo)
	mapHandler := handlers.NewMapHandler(mapService)
	routes.MapRoutes(app, mapHandler)
	routes.DashboardRoutes(app, dashboardHandler)
	routes.KeyRoutes(app, keyHandler)

	// Booths
	boothRepo := repository.NewBoothRepository(db)
	boothService := services.NewBoothService(boothRepo, storeRepo, notificationService, userService)
	boothHandler := handlers.NewBoothHandler(boothService)
	routes.BoothRoutes(app, boothHandler)

	return app
}

func getAllowedOrigins() string {
	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		// Default development origins
		return "http://localhost:3000,http://127.0.0.1:3000"
	}
	return origins
}
