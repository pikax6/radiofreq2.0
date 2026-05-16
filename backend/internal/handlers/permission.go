package handlers

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/models"
)

const (
	PermissionUserView          = "user:view"
	PermissionUserCreate        = "user:create"
	PermissionUserUpdate        = "user:update"
	PermissionUserDisable       = "user:disable"
	PermissionUserResetPassword = "user:reset_password"
	PermissionUserAssignGroups  = "user:assign_groups"
	PermissionGroupView         = "group:view"
	PermissionGroupCreate       = "group:create"
	PermissionGroupUpdate       = "group:update"
	PermissionGroupDelete       = "group:delete"
	PermissionDocumentView      = "document:view"
	PermissionDocumentUpload    = "document:upload"
	PermissionDocumentUpdate    = "document:update"
	PermissionDocumentDelete    = "document:delete"
	PermissionDocumentReextract = "document:reextract"
	PermissionAuditView         = "audit:view"
)

var AllPermissions = []string{
	PermissionUserView,
	PermissionUserCreate,
	PermissionUserUpdate,
	PermissionUserDisable,
	PermissionUserResetPassword,
	PermissionUserAssignGroups,
	PermissionGroupView,
	PermissionGroupCreate,
	PermissionGroupUpdate,
	PermissionGroupDelete,
	PermissionDocumentView,
	PermissionDocumentUpload,
	PermissionDocumentUpdate,
	PermissionDocumentDelete,
	PermissionDocumentReextract,
	PermissionAuditView,
}

func (h *Handler) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, permissions, ok := h.currentUserWithPermissions(c)
		if !ok {
			return
		}

		if !hasPermission(permissions, permission) {
			c.JSON(http.StatusForbidden, gin.H{"message": "permission denied"})
			c.Abort()
			return
		}

		c.Set("currentUser", user)
		c.Set("permissions", permissions)
		c.Next()
	}
}

func (h *Handler) currentUserWithPermissions(c *gin.Context) (models.UserDoc, []string, bool) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		c.Abort()
		return models.UserDoc{}, nil, false
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var user models.UserDoc
	if err := h.Cols.Users.FindOne(ctx, bson.M{"id": userID}).Decode(&user); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "login state invalid"})
		c.Abort()
		return models.UserDoc{}, nil, false
	}
	if normalizeUserStatus(user.Status) != "active" {
		c.JSON(http.StatusForbidden, gin.H{"message": "account disabled"})
		c.Abort()
		return models.UserDoc{}, nil, false
	}

	permissions, err := h.resolveUserPermissions(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to resolve permissions"})
		c.Abort()
		return models.UserDoc{}, nil, false
	}

	return user, permissions, true
}

func (h *Handler) resolveUserPermissions(ctx context.Context, user models.UserDoc) ([]string, error) {
	set := map[string]struct{}{}
	groupIDs := normalizedGroupIDs(user)

	if len(groupIDs) > 0 {
		cursor, err := h.Cols.PermissionGroups.Find(ctx, bson.M{"id": bson.M{"$in": groupIDs}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var group models.PermissionGroupDoc
			if err := cursor.Decode(&group); err != nil {
				return nil, err
			}
			for _, permission := range group.Permissions {
				permission = strings.TrimSpace(permission)
				if permission != "" {
					set[permission] = struct{}{}
				}
			}
		}
		if err := cursor.Err(); err != nil {
			return nil, err
		}
	}

	if len(set) == 0 && strings.EqualFold(strings.TrimSpace(user.Role), "admin") {
		for _, permission := range AllPermissions {
			set[permission] = struct{}{}
		}
	}

	permissions := make([]string, 0, len(set))
	for permission := range set {
		permissions = append(permissions, permission)
	}
	sort.Strings(permissions)
	return permissions, nil
}

func normalizedGroupIDs(user models.UserDoc) []string {
	seen := map[string]struct{}{}
	groups := make([]string, 0, len(user.GroupIDs)+1)
	for _, groupID := range user.GroupIDs {
		groupID = strings.TrimSpace(groupID)
		if groupID == "" {
			continue
		}
		if _, exists := seen[groupID]; exists {
			continue
		}
		seen[groupID] = struct{}{}
		groups = append(groups, groupID)
	}
	if len(groups) == 0 && strings.EqualFold(strings.TrimSpace(user.Role), "admin") {
		groups = append(groups, "super_admin")
	}
	return groups
}

func hasPermission(permissions []string, required string) bool {
	for _, permission := range permissions {
		if permission == required || permission == "*" {
			return true
		}
	}
	return false
}

func normalizeUserStatus(status string) string {
	status = strings.TrimSpace(status)
	if status == "" {
		return "active"
	}
	return status
}

func currentAdminUser(c *gin.Context) (models.UserDoc, bool) {
	value, exists := c.Get("currentUser")
	if !exists {
		return models.UserDoc{}, false
	}
	user, ok := value.(models.UserDoc)
	return user, ok
}

func (h *Handler) writeAuditLog(ctx context.Context, actor models.UserDoc, action string, resource string, resourceID string, payload map[string]any) {
	if payload == nil {
		payload = map[string]any{}
	}
	log := models.AuditLogDoc{
		ID:         "audit-" + primitive.NewObjectID().Hex(),
		ActorID:    actor.ID,
		ActorName:  actor.Username,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Payload:    payload,
		CreatedAt:  time.Now().UTC(),
	}
	_, _ = h.Cols.AuditLogs.InsertOne(ctx, log)
}
