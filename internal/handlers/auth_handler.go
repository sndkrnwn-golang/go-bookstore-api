package handlers

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Service *service.AuthService
}

func (h *AuthHandler) Register(c *gin.Context) {
	var user models.User

	err := c.ShouldBindJSON(&user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	err = h.Service.Register(user)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "register success",
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var payload struct {
		Email string `json: "email"`
		Password string `json: "password"`
	}

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})

		return
	}

	token, err := h.Service.Login(
		payload.Email,
		payload.Password,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "invalid credentials",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
