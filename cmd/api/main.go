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
	qantity := 4
	log.Println(qantity)
	// Connect to database
	db, err := gorm.Open(sqlite.Open("notes.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	//do migration like create, insert and update
	if err := migrations.Run(db); err != nil {
		log.Fatal(err)
	}

	//dependency injection
	userRepo := repository.NewLoginUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userH := handler.NewUserHandler(userSvc)

	if err := godotenv.Load(); err != nil {
		log.Fatal("no .env file found:", err)
	}

	url := os.Getenv("FRONTEND_URL")
	log.Println(url)

	r := router.New(userH, url)
	app := middleware.CORS(url)(r)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", app))
}
