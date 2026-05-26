package main

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/config"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/handlers"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/repository"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/routes"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/service"
	"log"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("./../../.env")

	if err != nil {
		log.Fatal("failed to load env")
	}

	log.Println("env loaded")

	db, err := config.ConnectDB()

	if err != nil {
		log.Fatal(err)
	}

	bookRepo := &repository.BookRepository{
		DB: db,
	}

	bookService := &service.BookService{
		Repo: bookRepo,
	}

	bookHandler := &handlers.BookHandler{
		Service: bookService,
	}

	authRepo := &repository.AuthRepository{
		DB: db,
	}

	authService := &service.AuthService{
		Repo: authRepo,
	}

	authHandler := &handlers.AuthHandler{
		Service: authService,
	}

	r := gin.Default()

	routes.SetupRoutes(
		r,
		bookHandler,
		authHandler,
	)

	r.Run(":8080")
}
