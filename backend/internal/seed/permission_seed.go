package seed

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/db"
	"radiofreq/backend/internal/models"
	"radiofreq/backend/internal/service"
)

var seedAllPermissions = []string{
	"user:view",
	"user:create",
	"user:update",
	"user:disable",
	"user:reset_password",
	"user:assign_groups",
	"group:view",
	"group:create",
	"group:update",
	"group:delete",
	"document:view",
	"document:upload",
	"document:update",
	"document:delete",
	"document:reextract",
	"audit:view",
}

func defaultPermissionGroups() []models.PermissionGroupDoc {
	now := time.Now().UTC()
	return []models.PermissionGroupDoc{
		{ID: "super_admin", Name: "\u7cfb\u7edf\u7ba1\u7406\u5458", Description: "\u62e5\u6709\u5168\u90e8\u540e\u53f0\u7ba1\u7406\u6743\u9650", Permissions: seedAllPermissions, BuiltIn: true, CreatedAt: now, UpdatedAt: now},
		{ID: "document_admin", Name: "\u6587\u6863\u7ba1\u7406\u5458", Description: "\u7ba1\u7406\u6587\u6863\u4e0a\u4f20\u3001\u7f16\u8f91\u3001\u5220\u9664\u548c\u5168\u6587\u63d0\u53d6", Permissions: []string{"document:view", "document:upload", "document:update", "document:delete", "document:reextract"}, BuiltIn: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user_admin", Name: "\u7528\u6237\u7ba1\u7406\u5458", Description: "\u7ba1\u7406\u7528\u6237\u548c\u67e5\u770b\u6743\u9650\u7ec4", Permissions: []string{"user:view", "user:create", "user:update", "user:disable", "user:reset_password", "user:assign_groups", "group:view"}, BuiltIn: true, CreatedAt: now, UpdatedAt: now},
		{ID: "viewer", Name: "\u53ea\u8bfb\u7528\u6237", Description: "\u4ec5\u53ef\u67e5\u770b\u6587\u6863\u7ba1\u7406\u5217\u8868", Permissions: []string{"document:view"}, BuiltIn: true, CreatedAt: now, UpdatedAt: now},
	}
}

func EnsureBootstrapData(ctx context.Context, cols *db.Collections) error {
	for _, group := range defaultPermissionGroups() {
		_, err := cols.PermissionGroups.UpdateOne(ctx, bson.M{"id": group.ID}, bson.M{"$set": group}, options.Update().SetUpsert(true))
		if err != nil {
			return err
		}
	}

	now := time.Now().UTC()
	hashedPassword, err := service.HashPassword("admin123")
	if err != nil {
		return err
	}
	admin := models.UserDoc{ID: "u-admin", Username: "admin", Password: hashedPassword, DisplayName: "\u7cfb\u7edf\u7ba1\u7406\u5458", Role: "admin", GroupIDs: []string{"super_admin"}, Status: "active", CreatedAt: now, UpdatedAt: now}
	_, err = cols.Users.UpdateOne(ctx, bson.M{"username": "admin"}, bson.M{"$set": admin}, options.Update().SetUpsert(true))
	if err != nil {
		return err
	}
	return migratePlaintextPasswords(ctx, cols)
}

func ensureDefaultAdmin(users []models.UserDoc) []models.UserDoc {
	for index := range users {
		if strings.EqualFold(strings.TrimSpace(users[index].Username), "admin") {
			if users[index].ID == "" {
				users[index].ID = "u-admin"
			}
			if users[index].Password == "" {
				users[index].Password = "admin123"
			}
			if !service.IsPasswordHash(users[index].Password) {
				if hashedPassword, err := service.HashPassword(users[index].Password); err == nil {
					users[index].Password = hashedPassword
				}
			}
			if len(users[index].GroupIDs) == 0 {
				users[index].GroupIDs = []string{"super_admin"}
			}
			if users[index].Status == "" {
				users[index].Status = "active"
			}
			return users
		}
	}

	now := time.Now().UTC()
	hashedPassword, _ := service.HashPassword("admin123")
	return append(users, models.UserDoc{ID: "u-admin", Username: "admin", Password: hashedPassword, DisplayName: "\u7cfb\u7edf\u7ba1\u7406\u5458", Role: "admin", GroupIDs: []string{"super_admin"}, Status: "active", CreatedAt: now, UpdatedAt: now})
}

func migratePlaintextPasswords(ctx context.Context, cols *db.Collections) error {
	cursor, err := cols.Users.Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var user models.UserDoc
		if err := cursor.Decode(&user); err != nil {
			return err
		}
		if service.IsPasswordHash(user.Password) {
			continue
		}
		hashed, err := service.HashPassword(user.Password)
		if err != nil {
			return err
		}
		if _, err := cols.Users.UpdateOne(ctx, bson.M{"id": user.ID}, bson.M{"$set": bson.M{"password": hashed}}); err != nil {
			return err
		}
	}
	return cursor.Err()
}

func parseCSVList(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return []string{}
	}
	var parsed []string
	if strings.HasPrefix(value, "[") && json.Unmarshal([]byte(value), &parsed) == nil {
		return cleanSeedStringSlice(parsed)
	}
	return cleanSeedStringSlice(strings.Split(value, ";"))
}

func cleanSeedStringSlice(values []string) []string {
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
