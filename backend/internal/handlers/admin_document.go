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
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

type adminDocumentsResponse struct {
	Items    []models.DocumentDoc `json:"items"`
	Total    int64                `json:"total"`
	Page     int64                `json:"page"`
	PageSize int64                `json:"pageSize"`
}

type adminDocumentUpdateRequest struct {
	Title     string `json:"title"`
	Snippet   string `json:"snippet"`
	UpdatedAt string `json:"updatedAt"`
}

type adminDocumentDeleteRequest struct {
	HardDelete bool `json:"hardDelete"`
}

func (h *Handler) AdminListDocuments(c *gin.Context) {
	page := parsePage(c.Query("page"), 1)
	pageSize := clampPageSize(parsePage(c.Query("pageSize"), 20))
	includeDeleted := strings.EqualFold(strings.TrimSpace(c.Query("includeDeleted")), "true")
	filter := bson.M{}
	if !includeDeleted {
		filter = activeDocumentFilter()
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		pattern := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"title": primitive.Regex{Pattern: pattern, Options: "i"}},
			{"fileName": primitive.Regex{Pattern: pattern, Options: "i"}},
			{"snippet": primitive.Regex{Pattern: pattern, Options: "i"}},
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	total, err := h.Cols.Documents.CountDocuments(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to count documents"})
		return
	}
	cursor, err := h.Cols.Documents.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetSkip((page-1)*pageSize).SetLimit(pageSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to list documents"})
		return
	}
	defer cursor.Close(ctx)
	items := make([]models.DocumentDoc, 0)
	if err := cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode documents"})
		return
	}
	c.JSON(http.StatusOK, adminDocumentsResponse{Items: items, Total: total, Page: page, PageSize: pageSize})
}

func (h *Handler) AdminUploadDocument(c *gin.Context) {
	h.UploadDocument(c)
	if c.Writer.Status() == http.StatusCreated {
		actor, _ := currentAdminUser(c)
		ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
		defer cancel()
		h.writeAuditLog(ctx, actor, "document.upload", "document", "", nil)
	}
}

func (h *Handler) AdminGetDocument(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var document models.DocumentDoc
	if err := h.Cols.Documents.FindOne(ctx, bson.M{"id": documentID}).Decode(&document); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}
	c.JSON(http.StatusOK, document)
}

func (h *Handler) AdminUpdateDocument(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	var request adminDocumentUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}
	update := bson.M{}
	if strings.TrimSpace(request.Title) != "" {
		update["title"] = strings.TrimSpace(request.Title)
	}
	if request.Snippet != "" {
		update["snippet"] = strings.TrimSpace(request.Snippet)
	}
	if strings.TrimSpace(request.UpdatedAt) != "" {
		updatedAt, err := normalizeUpdatedAt(request.UpdatedAt)
		if err != nil {
			badRequest(c, "updatedAt must be YYYY-MM-DD or RFC3339")
			return
		}
		update["updatedAt"] = updatedAt
	}
	if len(update) == 0 {
		badRequest(c, "no fields to update")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	result, err := h.Cols.Documents.UpdateOne(ctx, bson.M{"id": documentID}, bson.M{"$set": update})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "document.update", "document", documentID, update)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminDeleteDocument(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	var request adminDocumentDeleteRequest
	_ = c.ShouldBindJSON(&request)

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()
	actor, _ := currentAdminUser(c)

	if request.HardDelete {
		var document models.DocumentDoc
		if err := h.Cols.Documents.FindOne(ctx, bson.M{"id": documentID}).Decode(&document); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
			return
		}
		if strings.TrimSpace(document.StorageKey) != "" {
			_ = h.deleteDocumentObject(ctx, document.StorageKey)
		}
		result, err := h.Cols.Documents.DeleteOne(ctx, bson.M{"id": documentID})
		if err != nil || result.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
			return
		}
		h.writeAuditLog(ctx, actor, "document.hard_delete", "document", documentID, nil)
		c.Status(http.StatusNoContent)
		return
	}

	now := time.Now().UTC()
	result, err := h.Cols.Documents.UpdateOne(ctx, bson.M{"id": documentID}, bson.M{"$set": bson.M{"deletedAt": now}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}
	h.writeAuditLog(ctx, actor, "document.delete", "document", documentID, nil)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminRestoreDocument(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	result, err := h.Cols.Documents.UpdateOne(ctx, bson.M{"id": documentID}, bson.M{"$unset": bson.M{"deletedAt": ""}})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "document.restore", "document", documentID, nil)
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminReextractDocument(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*requestTimeout())
	defer cancel()

	var document models.DocumentDoc
	if err := h.Cols.Documents.FindOne(ctx, bson.M{"id": documentID}).Decode(&document); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}
	content, err := h.extractDocumentTextFromS3(ctx, document)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "failed to extract searchable text from document"})
		return
	}
	snippet := buildSnippetFromExtractedText(content, document.Title)
	_, err = h.Cols.Documents.UpdateOne(ctx, bson.M{"id": documentID}, bson.M{"$set": bson.M{"content": content, "snippet": snippet}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update extracted text"})
		return
	}
	actor, _ := currentAdminUser(c)
	h.writeAuditLog(ctx, actor, "document.reextract", "document", documentID, nil)
	c.Status(http.StatusNoContent)
}
