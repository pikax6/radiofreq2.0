package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/models"
	"radiofreq/backend/internal/service"
)

type profileUpdateRequest struct {
	DisplayName string `json:"displayName"`
}

type passwordUpdateRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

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
	if err != nil || !service.VerifyPassword(user.Password, password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
		return
	}
	if !service.IsPasswordHash(user.Password) {
		if hashed, hashErr := service.HashPassword(password); hashErr == nil {
			_, _ = h.Cols.Users.UpdateOne(ctx, bson.M{"id": user.ID}, bson.M{"$set": bson.M{"password": hashed}})
		}
	}
	if normalizeUserStatus(user.Status) != "active" {
		c.JSON(http.StatusForbidden, gin.H{"message": "账号已禁用"})
		return
	}

	permissions, err := h.resolveUserPermissions(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to resolve permissions"})
		return
	}

	token, err := service.GenerateToken(user.ID, h.Cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to issue token"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User:  user.ToProfile(permissions),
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
	if normalizeUserStatus(user.Status) != "active" {
		c.JSON(http.StatusForbidden, gin.H{"message": "账号已禁用"})
		return
	}

	permissions, err := h.resolveUserPermissions(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to resolve permissions"})
		return
	}

	c.JSON(http.StatusOK, user.ToProfile(permissions))
}

func (h *Handler) UpdateCurrentUserProfile(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	var request profileUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	displayName := strings.TrimSpace(request.DisplayName)
	if displayName == "" {
		badRequest(c, "displayName is required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	result, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": bson.M{"displayName": displayName, "updatedAt": time.Now().UTC()}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}

	var user models.UserDoc
	if err := h.Cols.Users.FindOne(ctx, bson.M{"id": userID}).Decode(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load updated profile"})
		return
	}
	permissions, _ := h.resolveUserPermissions(ctx, user)
	c.JSON(http.StatusOK, user.ToProfile(permissions))
}

func (h *Handler) UpdateCurrentUserPassword(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	var request passwordUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	if strings.TrimSpace(request.CurrentPassword) == "" || strings.TrimSpace(request.NewPassword) == "" {
		badRequest(c, "currentPassword and newPassword are required")
		return
	}
	if len([]rune(request.NewPassword)) < 6 {
		badRequest(c, "newPassword must be at least 6 characters")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var user models.UserDoc
	if err := h.Cols.Users.FindOne(ctx, bson.M{"id": userID}).Decode(&user); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	if !service.VerifyPassword(user.Password, request.CurrentPassword) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "当前密码错误"})
		return
	}
	hashedPassword, err := service.HashPassword(request.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to hash password"})
		return
	}
	if _, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": bson.M{"password": hashedPassword, "updatedAt": time.Now().UTC()}}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update password"})
		return
	}

	c.Status(http.StatusNoContent)
}
