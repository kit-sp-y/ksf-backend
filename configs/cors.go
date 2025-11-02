package configs

import (
	"strings"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"github.com/gofiber/fiber/v2/middleware/cors"
)


func GetCORSConfig() cors.Config {
	allowed := utils.GetAllowedOrigins()
	return cors.Config{
		AllowOrigins:     strings.Join(allowed, ","),
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With,X-CSRF-Token",
		AllowCredentials: true,    
		ExposeHeaders:    "Content-Length",
		MaxAge:           86400,
	}
}
