package main

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/configs"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/migration"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db := configs.InitDatabase()
	migration.AutoMigrate(db)
	migration.Seed(db)
	app := configs.SetupServer(db)
	app.Static("/uploads", "./uploads")
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	log.Printf("Server running at http://%s:%s", host, port)

	log.Fatal(app.Listen(host + ":" + port))
}
