package handlers

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

type BookHandler struct {
	Service *service.BookService
}

func (h *BookHandler) CreateBook(
	c *gin.Context,
) {
	var book models.Book

	err := c.ShouldBindJSON(&book)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	err = h.Service.CreateBook(book)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "book created",
	})
}

func (h *BookHandler) GetBooks(
	c *gin.Context,
) {
	books, err := h.Service.GetBooks()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": books,
	})
}

func (h *BookHandler) GetBookByID(
	c *gin.Context,
) {
	id := c.Param("id")

	books, err := h.Service.GetBookByID(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "book not found",
		})

		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data": books,
	})
}

func (h *BookHandler) UpdateBook(
	c *gin.Context,
) {
	id := c.Param("id")

	var book models.Book

	err := c.ShouldBindJSON(&book)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	err = h.Service.UpdateBook(id, book)

	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})

		return
	}

	
	c.JSON(http.StatusOK, gin.H{
		"message": "book updated",
	})
}


func (h *BookHandler) DeleteBook(
	c *gin.Context,
) {
	id := c.Param("id")

	err := h.Service.DeleteBook(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "book deleted",
	})
}