package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pahari47/bidart/internal/services"
)

// UserHandler is the handler for the user model
type UserHandler struct {
	service *services.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// CreateUserRequest is the struct represent json that client allowed to send
type CreateUserRequest struct {
	Name string `json:"name"`
	Email string `json:"email"`
	Password string `json:"password"`
}

// CreateUser is the handler for the http create user request
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.service.Create(
		c.Request.Context(),
		services.CreateUserInput{
			Name: req.Name,
			Email: req.Email,
			PasswordHash: req.Password,
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create user",
		})
		return
	}

	c.JSON(http.StatusCreated, user)
}