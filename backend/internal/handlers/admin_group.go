package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

type permissionGroupRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func (h *Handler) AdminListPermissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": AllPermissions})
}

func (h *Handler) AdminListPermissionGroups(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	cursor, err := h.Cols.PermissionGroups.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "builtIn", Value: -1}, {Key: "name", Value: 1}}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to list permission groups"})
		return
	}
	defer cursor.Close(ctx)
	items := make([]models.PermissionGroupDoc, 0)
	if err := cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode permission groups"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminGetPermissionGroup(c *gin.Context) {
	groupID := strings.TrimSpace(c.Param("groupId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var group models.PermissionGroupDoc
	if err := h.Cols.PermissionGroups.FindOne(ctx, bson.M{"id": groupID}).Decode(&group); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "permission group not found"})
		return
	}
	c.JSON(http.StatusOK, group)
}

func (h *Handler) AdminCreatePermissionGroup(c *gin.Context) {
	var request permissionGroupRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	name := strings.TrimSpace(request.Name)
	if name == "" {
		badRequest(c, "name is required")
		return
	}
	now := time.Now().UTC()
	group := models.PermissionGroupDoc{
		ID:          "group-" + primitive.NewObjectID().Hex(),
		Name:        name,
		Description: strings.TrimSpace(request.Description),
		Permissions: cleanStringSlice(request.Permissions),
		BuiltIn:     false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	if _, err := h.Cols.PermissionGroups.InsertOne(ctx, group); err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "failed to create permission group"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "group.create", "permission_group", group.ID, map[string]any{"name": group.Name})
	c.JSON(http.StatusCreated, group)
}

func (h *Handler) AdminUpdatePermissionGroup(c *gin.Context) {
	groupID := strings.TrimSpace(c.Param("groupId"))
	var request permissionGroupRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	update := bson.M{"updatedAt": time.Now().UTC()}
	if strings.TrimSpace(request.Name) != "" {
		update["name"] = strings.TrimSpace(request.Name)
	}
	update["description"] = strings.TrimSpace(request.Description)
	update["permissions"] = cleanStringSlice(request.Permissions)

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.PermissionGroups.UpdateOne(ctx, bson.M{"id": groupID}, bson.M{"$set": update})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "permission group not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "group.update", "permission_group", groupID, update)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminDeletePermissionGroup(c *gin.Context) {
	groupID := strings.TrimSpace(c.Param("groupId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var group models.PermissionGroupDoc
	if err := h.Cols.PermissionGroups.FindOne(ctx, bson.M{"id": groupID}).Decode(&group); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "permission group not found"})
		return
	}
	if group.BuiltIn {
		badRequest(c, "built-in permission group cannot be deleted")
		return
	}
	inUse, err := h.Cols.Users.CountDocuments(ctx, bson.M{"groupIds": groupID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to check group usage"})
		return
	}
	if inUse > 0 {
		badRequest(c, "permission group is in use")
		return
	}
	_, err = h.Cols.PermissionGroups.DeleteOne(ctx, bson.M{"id": groupID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete permission group"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "group.delete", "permission_group", groupID, nil)
	c.Status(http.StatusNoContent)
}
