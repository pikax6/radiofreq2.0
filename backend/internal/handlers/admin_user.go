package handlers

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
	"radiofreq/backend/internal/service"
)

type adminUserRequest struct {
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	DisplayName string   `json:"displayName"`
	Role        string   `json:"role"`
	GroupIDs    []string `json:"groupIds"`
	Status      string   `json:"status"`
}

type adminUserStatusRequest struct {
	Status string `json:"status"`
}

type adminResetPasswordRequest struct {
	Password string `json:"password"`
}

type adminUserGroupsRequest struct {
	GroupIDs []string `json:"groupIds"`
}

type adminUsersResponse struct {
	Items    []models.UserProfile `json:"items"`
	Total    int64                `json:"total"`
	Page     int64                `json:"page"`
	PageSize int64                `json:"pageSize"`
}

func (h *Handler) AdminListUsers(c *gin.Context) {
	page := parsePage(c.Query("page"), 1)
	pageSize := clampPageSize(parsePage(c.Query("pageSize"), 20))
	filter := bson.M{}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		pattern := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"username": primitive.Regex{Pattern: pattern, Options: "i"}},
			{"displayName": primitive.Regex{Pattern: pattern, Options: "i"}},
		}
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		filter["status"] = status
	}
	if groupID := strings.TrimSpace(c.Query("groupId")); groupID != "" {
		filter["groupIds"] = groupID
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	total, err := h.Cols.Users.CountDocuments(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to count users"})
		return
	}

	cursor, err := h.Cols.Users.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "username", Value: 1}}).SetSkip((page-1)*pageSize).SetLimit(pageSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to list users"})
		return
	}
	defer cursor.Close(ctx)

	items := make([]models.UserProfile, 0)
	for cursor.Next(ctx) {
		var user models.UserDoc
		if err := cursor.Decode(&user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode user"})
			return
		}
		permissions, _ := h.resolveUserPermissions(ctx, user)
		items = append(items, user.ToProfile(permissions))
	}
	c.JSON(http.StatusOK, adminUsersResponse{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) AdminCreateUser(c *gin.Context) {
	var request adminUserRequest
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
	hashedPassword, err := service.HashPassword(password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to hash password"})
		return
	}

	now := time.Now().UTC()
	user := models.UserDoc{
		ID:          "u-" + primitive.NewObjectID().Hex(),
		Username:    username,
		Password:    hashedPassword,
		DisplayName: strings.TrimSpace(request.DisplayName),
		Role:        firstNonEmpty(request.Role, "user"),
		GroupIDs:    cleanStringSlice(request.GroupIDs),
		Status:      firstNonEmpty(request.Status, "active"),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	if _, err := h.Cols.Users.InsertOne(ctx, user); err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "failed to create user"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "user.create", "user", user.ID, map[string]any{"username": user.Username})
	permissions, _ := h.resolveUserPermissions(ctx, user)
	c.JSON(http.StatusCreated, user.ToProfile(permissions))
}

func (h *Handler) AdminGetUser(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var user models.UserDoc
	if err := h.Cols.Users.FindOne(ctx, bson.M{"id": userID}).Decode(&user); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	permissions, _ := h.resolveUserPermissions(ctx, user)
	c.JSON(http.StatusOK, user.ToProfile(permissions))
}

func (h *Handler) AdminUpdateUser(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	var request adminUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	update := bson.M{"updatedAt": time.Now().UTC()}
	if strings.TrimSpace(request.DisplayName) != "" {
		update["displayName"] = strings.TrimSpace(request.DisplayName)
	}
	if strings.TrimSpace(request.Role) != "" {
		update["role"] = strings.TrimSpace(request.Role)
	}
	if request.GroupIDs != nil {
		update["groupIds"] = cleanStringSlice(request.GroupIDs)
	}
	if strings.TrimSpace(request.Status) != "" {
		update["status"] = strings.TrimSpace(request.Status)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": update})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "user.update", "user", userID, update)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminUpdateUserStatus(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	actor, _ := currentAdminUser(c)
	if actor.ID == userID {
		badRequest(c, "cannot change your own status")
		return
	}
	var request adminUserStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	status := strings.TrimSpace(request.Status)
	if status != "active" && status != "disabled" {
		badRequest(c, "status must be active or disabled")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": bson.M{"status": status, "updatedAt": time.Now().UTC()}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	h.writeAuditLog(ctx, actor, "user.status", "user", userID, map[string]any{"status": status})
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminResetUserPassword(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	var request adminResetPasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	if strings.TrimSpace(request.Password) == "" {
		badRequest(c, "password is required")
		return
	}
	hashedPassword, err := service.HashPassword(request.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to hash password"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": bson.M{"password": hashedPassword, "updatedAt": time.Now().UTC()}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "user.reset_password", "user", userID, nil)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminDeleteUser(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	actor, _ := currentAdminUser(c)
	if actor.ID == userID {
		badRequest(c, "cannot delete yourself")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Users.DeleteOne(ctx, bson.M{"id": userID})
	if err != nil || result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	h.writeAuditLog(ctx, actor, "user.delete", "user", userID, nil)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminUpdateUserGroups(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	var request adminUserGroupsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	groups := cleanStringSlice(request.GroupIDs)
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Users.UpdateOne(ctx, bson.M{"id": userID}, bson.M{"$set": bson.M{"groupIds": groups, "updatedAt": time.Now().UTC()}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "user.assign_groups", "user", userID, map[string]any{"groupIds": groups})
	c.Status(http.StatusNoContent)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func cleanStringSlice(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

var _ = mongo.ErrNoDocuments
