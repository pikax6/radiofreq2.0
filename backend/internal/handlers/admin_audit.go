package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

type auditLogsResponse struct {
	Items    []models.AuditLogDoc `json:"items"`
	Total    int64                `json:"total"`
	Page     int64                `json:"page"`
	PageSize int64                `json:"pageSize"`
}

func (h *Handler) AdminListAuditLogs(c *gin.Context) {
	page := parsePage(c.Query("page"), 1)
	pageSize := clampPageSize(parsePage(c.Query("pageSize"), 20))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	total, err := h.Cols.AuditLogs.CountDocuments(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to count audit logs"})
		return
	}
	cursor, err := h.Cols.AuditLogs.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip((page-1)*pageSize).SetLimit(pageSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to list audit logs"})
		return
	}
	defer cursor.Close(ctx)
	items := make([]models.AuditLogDoc, 0)
	if err := cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode audit logs"})
		return
	}
	c.JSON(http.StatusOK, auditLogsResponse{Items: items, Total: total, Page: page, PageSize: pageSize})
}
