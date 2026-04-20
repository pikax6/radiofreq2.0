package handlers

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

func (h *Handler) SearchDocuments(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	fullText := false

	if raw := strings.TrimSpace(c.DefaultQuery("fullText", "false")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			badRequest(c, "fullText must be boolean")
			return
		}
		fullText = parsed
	}

	page := parsePage(c.Query("page"), 1)
	pageSize := clampPageSize(parsePage(c.Query("pageSize"), 20))

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	textFilter := bson.M{}
	if keyword != "" {
		if fullText {
			textFilter = bson.M{"$text": bson.M{"$search": keyword}}
		} else {
			pattern := regexp.QuoteMeta(keyword)
			textFilter = bson.M{"title": primitive.Regex{Pattern: pattern, Options: "i"}}
		}
	}

	total, documents, err := h.queryDocuments(ctx, textFilter, fullText && keyword != "", page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search documents"})
		return
	}

	// MongoDB 原生 text index 对中文分词命中不稳定，若全文检索无结果则退化到字段正则匹配。
	if fullText && keyword != "" && total == 0 && containsHan(keyword) {
		pattern := regexp.QuoteMeta(keyword)
		fallbackFilter := bson.M{
			"$or": []bson.M{
				{"title": primitive.Regex{Pattern: pattern, Options: "i"}},
				{"snippet": primitive.Regex{Pattern: pattern, Options: "i"}},
				{"content": primitive.Regex{Pattern: pattern, Options: "i"}},
				{"fileName": primitive.Regex{Pattern: pattern, Options: "i"}},
			},
		}

		total, documents, err = h.queryDocuments(ctx, fallbackFilter, false, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search documents"})
			return
		}
	}

	items := make([]models.DocumentItem, 0, len(documents))
	for _, document := range documents {
		items = append(items, models.DocumentItem{
			ID:          document.ID,
			Title:       document.Title,
			FileName:    document.FileName,
			Snippet:     document.Snippet,
			UpdatedAt:   document.UpdatedAt,
			PreviewURL:  document.PreviewURL,
			DownloadURL: document.DownloadURL,
		})
	}

	c.JSON(http.StatusOK, models.DocumentSearchResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) GetDocumentAccess(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	if documentID == "" {
		badRequest(c, "documentId is required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var document models.DocumentDoc
	if err := h.Cols.Documents.FindOne(ctx, bson.M{"id": documentID}).Decode(&document); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "文档不存在"})
		return
	}

	expiresAt := time.Now().UTC().Add(time.Duration(h.Cfg.TempURLTTLMinutes) * time.Minute)
	downloadURL := h.buildTemporaryURL(document.ID, "download", expiresAt)

	var previewURL *string
	canPreview := false
	if document.PreviewURL != nil && strings.TrimSpace(*document.PreviewURL) != "" {
		canPreview = true
		url := h.buildTemporaryURL(document.ID, "preview", expiresAt)
		previewURL = &url
	}

	response := models.DocumentAccessResponse{
		DocumentID:  document.ID,
		FileName:    document.FileName,
		CanPreview:  canPreview,
		PreviewURL:  previewURL,
		DownloadURL: downloadURL,
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) queryDocuments(
	ctx context.Context,
	filter bson.M,
	useTextScore bool,
	page int64,
	pageSize int64,
) (int64, []models.DocumentDoc, error) {
	total, err := h.Cols.Documents.CountDocuments(ctx, filter)
	if err != nil {
		return 0, nil, err
	}

	skip := (page - 1) * pageSize
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(pageSize).
		SetSort(bson.D{{Key: "updatedAt", Value: -1}})

	if useTextScore {
		findOptions.SetProjection(bson.M{"score": bson.M{"$meta": "textScore"}})
		findOptions.SetSort(bson.D{{Key: "score", Value: bson.M{"$meta": "textScore"}}, {Key: "updatedAt", Value: -1}})
	}

	cursor, err := h.Cols.Documents.Find(ctx, filter, findOptions)
	if err != nil {
		return 0, nil, err
	}
	defer cursor.Close(ctx)

	documents := make([]models.DocumentDoc, 0)
	if err := cursor.All(ctx, &documents); err != nil {
		return 0, nil, err
	}

	return total, documents, nil
}

func containsHan(input string) bool {
	for _, r := range input {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
