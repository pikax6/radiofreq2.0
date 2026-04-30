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

		metaGroup := api.Group("/meta", auth)
		metaGroup.GET("/versions", handler.GetVersions)
		metaGroup.GET("/regions", handler.GetRegions)

		frequencyGroup := api.Group("/frequency", auth)
		frequencyGroup.POST("/search", handler.SearchFrequency)
		frequencyGroup.GET("/service-options", handler.GetFrequencyServiceOptions)
		frequencyGroup.POST("/search-by-service", handler.SearchFrequencyByService)
		frequencyGroup.GET("/footnotes/:footnoteId", handler.GetFootnote)

		documentGroup := api.Group("/documents", auth)
		documentGroup.GET("/search", handler.SearchDocuments)
		documentGroup.POST("/upload", handler.UploadDocument)
		documentGroup.GET("/:documentId/access", handler.GetDocumentAccess)

		smartGroup := api.Group("/smart", auth)
		smartGroup.POST("/query", handler.SmartQuery)

		historyGroup := api.Group("/search/history", auth)
		historyGroup.GET("", handler.GetSearchHistory)
		historyGroup.POST("", handler.AppendSearchHistory)
	}

	engine.GET("/temp/documents/:documentId/:kind", handler.ResolveTemporaryDocumentURL)
}
