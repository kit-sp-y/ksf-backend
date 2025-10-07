package main

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/configs"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/migration"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db := configs.InitDatabase()
	boothService := configs.CreateBoothService(db)
	c := cron.New()
	c.AddFunc("* * * * *", func() {
		_ = boothService.CancelExpiredPendingBooths()
	})
	c.Start()
	migration.AutoMigrate(db)
	migration.Seed(db)
	app := configs.SetupServer(db)
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	log.Printf("Server running at http://%s:%s", host, port)

	log.Fatal(app.Listen(host + ":" + port))
}
