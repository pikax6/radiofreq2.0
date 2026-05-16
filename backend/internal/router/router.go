package router

import (
	"github.com/gin-gonic/gin"
	"radiofreq/backend/internal/handlers"
)

func RegisterRoutes(engine *gin.Engine, handler *handlers.Handler, auth gin.HandlerFunc) {
	api := engine.Group("/api/v1")
	{
		authGroup := api.Group("/auth")
		authGroup.POST("/login", handler.Login)
		authGroup.GET("/me", auth, handler.GetCurrentUser)
		authGroup.PUT("/me", auth, handler.UpdateCurrentUserProfile)
		authGroup.PUT("/me/password", auth, handler.UpdateCurrentUserPassword)

		metaGroup := api.Group("/meta", auth)
		metaGroup.GET("/versions", handler.GetVersions)
		metaGroup.GET("/regions", handler.GetRegions)

		frequencyGroup := api.Group("/frequency", auth)
		frequencyGroup.POST("/search", handler.SearchFrequency)
		frequencyGroup.GET("/service-options", handler.GetFrequencyServiceOptions)
		frequencyGroup.POST("/search-by-service", handler.SearchFrequencyByService)
		frequencyGroup.GET("/footnotes/:footnoteId", handler.GetFootnote)

		footnoteGroup := api.Group("/footnotes", auth)
		footnoteGroup.GET("/search", handler.SearchFootnotes)
		footnoteGroup.GET("/relations", handler.SearchFootnoteRelations)

		documentGroup := api.Group("/documents", auth)
		documentGroup.GET("/search", handler.SearchDocuments)
		documentGroup.POST("/upload", handler.UploadDocument)
		documentGroup.GET("/:documentId/access", handler.GetDocumentAccess)

		adminGroup := api.Group("/admin", auth)
		adminGroup.GET("/permissions", handler.RequirePermission(handlers.PermissionGroupView), handler.AdminListPermissions)
		permissionGroups := adminGroup.Group("/permission-groups")
		permissionGroups.GET("", handler.RequirePermission(handlers.PermissionGroupView), handler.AdminListPermissionGroups)
		permissionGroups.GET("/:groupId", handler.RequirePermission(handlers.PermissionGroupView), handler.AdminGetPermissionGroup)
		permissionGroups.POST("", handler.RequirePermission(handlers.PermissionGroupCreate), handler.AdminCreatePermissionGroup)
		permissionGroups.PUT("/:groupId", handler.RequirePermission(handlers.PermissionGroupUpdate), handler.AdminUpdatePermissionGroup)
		permissionGroups.DELETE("/:groupId", handler.RequirePermission(handlers.PermissionGroupDelete), handler.AdminDeletePermissionGroup)

		adminUsers := adminGroup.Group("/users")
		adminUsers.GET("", handler.RequirePermission(handlers.PermissionUserView), handler.AdminListUsers)
		adminUsers.GET("/:userId", handler.RequirePermission(handlers.PermissionUserView), handler.AdminGetUser)
		adminUsers.POST("", handler.RequirePermission(handlers.PermissionUserCreate), handler.AdminCreateUser)
		adminUsers.PUT("/:userId", handler.RequirePermission(handlers.PermissionUserUpdate), handler.AdminUpdateUser)
		adminUsers.DELETE("/:userId", handler.RequirePermission(handlers.PermissionUserDisable), handler.AdminDeleteUser)
		adminUsers.PATCH("/:userId/status", handler.RequirePermission(handlers.PermissionUserDisable), handler.AdminUpdateUserStatus)
		adminUsers.POST("/:userId/reset-password", handler.RequirePermission(handlers.PermissionUserResetPassword), handler.AdminResetUserPassword)
		adminUsers.PUT("/:userId/groups", handler.RequirePermission(handlers.PermissionUserAssignGroups), handler.AdminUpdateUserGroups)

		adminDocuments := adminGroup.Group("/documents")
		adminDocuments.GET("", handler.RequirePermission(handlers.PermissionDocumentView), handler.AdminListDocuments)
		adminDocuments.GET("/:documentId", handler.RequirePermission(handlers.PermissionDocumentView), handler.AdminGetDocument)
		adminDocuments.POST("/upload", handler.RequirePermission(handlers.PermissionDocumentUpload), handler.AdminUploadDocument)
		adminDocuments.PUT("/:documentId", handler.RequirePermission(handlers.PermissionDocumentUpdate), handler.AdminUpdateDocument)
		adminDocuments.DELETE("/:documentId", handler.RequirePermission(handlers.PermissionDocumentDelete), handler.AdminDeleteDocument)
		adminDocuments.POST("/:documentId/restore", handler.RequirePermission(handlers.PermissionDocumentUpdate), handler.AdminRestoreDocument)
		adminDocuments.POST("/:documentId/reextract", handler.RequirePermission(handlers.PermissionDocumentReextract), handler.AdminReextractDocument)
		adminDocuments.GET("/:documentId/access", handler.RequirePermission(handlers.PermissionDocumentView), handler.GetDocumentAccess)

		adminGroup.GET("/audit-logs", handler.RequirePermission(handlers.PermissionAuditView), handler.AdminListAuditLogs)

		smartGroup := api.Group("/smart", auth)
		smartGroup.POST("/query", handler.SmartQuery)

		historyGroup := api.Group("/search/history", auth)
		historyGroup.GET("", handler.GetSearchHistory)
		historyGroup.POST("", handler.AppendSearchHistory)
	}

	engine.GET("/temp/documents/:documentId/:kind", handler.ResolveTemporaryDocumentURL)
}
