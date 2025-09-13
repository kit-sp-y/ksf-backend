package configs

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupServer(db *gorm.DB) *fiber.App {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, KSF Management Backend!")
	})

	// สามารถเพิ่ม route อื่นๆ ได้ที่นี่

	return app
}
