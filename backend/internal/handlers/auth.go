package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/models"
	"radiofreq/backend/internal/service"
)

func (h *Handler) Login(c *gin.Context) {
	var request models.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}

	username := strings.TrimSpace(request.Username)
	password := request.Password
	if username == "" || password == "" {
		badRequest(c, "username and password are required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var user models.UserDoc
	err := h.Cols.Users.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil || user.Password != password {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}

	token, err := service.GenerateToken(user.ID, h.Cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to issue token"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User:  user.ToProfile(),
	})
}

func (h *Handler) GetCurrentUser(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var user models.UserDoc
	err := h.Cols.Users.FindOne(ctx, bson.M{"id": userID}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "login state invalid"})
		return
	}

	c.JSON(http.StatusOK, user.ToProfile())
}
