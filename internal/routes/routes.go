package routes

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/handlers"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	bookHandler *handlers.BookHandler,
	authHandler *handlers.AuthHandler,
) {
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	protected := r.Group("/api")
	protected.Use(middleware.JWTMiddleware())
	{
		protected.POST(
			"/books",
			bookHandler.CreateBook,
		)

		protected.GET(
			"/books",
			bookHandler.GetBooks,
		)

		protected.GET(
			"/books/:id",
			bookHandler.GetBookByID,
		)

		protected.PUT(
			"/books/:id",
			bookHandler.UpdateBook,
		)

		protected.DELETE(
			"/books/:id",
			bookHandler.DeleteBook,
		)
	}
}
