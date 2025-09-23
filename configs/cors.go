package configs

import (
	"strings"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// GetCORSConfig returns CORS configuration based on environment
func GetCORSConfig() cors.Config {
	allowedOrigins := utils.GetAllowedOrigins()

	return cors.Config{
		AllowOrigins:     strings.Join(allowedOrigins, ","),
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With",
		AllowCredentials: true,
		ExposeHeaders:    "Content-Length",
		MaxAge:           86400, 
	}
}
