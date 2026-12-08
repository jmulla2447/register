package main

import (
	_ "embed"
	"log"
	"net/http"
	"os"
	"register/internal/handler"
	"register/internal/middleware"
	"register/internal/repository"
	"register/internal/router"
	"register/internal/service"
	"register/migrations"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	// Connect to database
	db, err := gorm.Open(sqlite.Open("notes.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := migrations.Run(db); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewLoginUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userH := handler.NewUserHandler(userSvc)

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found:", err)
	}

	url := os.Getenv("FRONTEND_URL")
	log.Println(url)

	r := router.New(userH, url)
	app := middleware.CORS(url)(r) // e.g. http://localhost:5173

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", app))
}
