package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/models"
)

type scoredDocument struct {
	Document models.DocumentDoc
	Score    int
}

var supportedDocumentExtensions = map[string]struct{}{
	".pdf":  {},
	".doc":  {},
	".docx": {},
	".docm": {},
	".dot":  {},
	".dotx": {},
	".rtf":  {},
	".wps":  {},
}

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

	var (
		total     int64
		documents []models.DocumentDoc
		err       error
	)

	switch {
	case keyword == "":
		total, documents, err = h.queryDocuments(ctx, activeDocumentFilter(), false, page, pageSize)
	case fullText:
		total, documents, err = h.queryDocuments(
			ctx,
			mergeDocumentFilter(bson.M{"$text": bson.M{"$search": keyword}}),
			true,
			page,
			pageSize,
		)
		if err == nil && total == 0 {
			pattern := regexp.QuoteMeta(keyword)
			fallbackFilter := mergeDocumentFilter(bson.M{
				"$or": []bson.M{
					{"title": primitive.Regex{Pattern: pattern, Options: "i"}},
					{"snippet": primitive.Regex{Pattern: pattern, Options: "i"}},
					{"content": primitive.Regex{Pattern: pattern, Options: "i"}},
					{"fileName": primitive.Regex{Pattern: pattern, Options: "i"}},
				},
			})
			total, documents, err = h.queryDocumentsByRelevance(ctx, fallbackFilter, keyword, page, pageSize, scoreFullTextRelevance)
		}
	default:
		pattern := regexp.QuoteMeta(keyword)
		titleFilter := mergeDocumentFilter(bson.M{"title": primitive.Regex{Pattern: pattern, Options: "i"}})
		total, documents, err = h.queryDocumentsByRelevance(ctx, titleFilter, keyword, page, pageSize, func(document models.DocumentDoc, query string) int {
			return scoreTitleRelevance(document.Title, query)
		})
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search documents"})
		return
	}

	items := buildDocumentItems(documents)

	c.JSON(http.StatusOK, models.DocumentSearchResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) UploadDocument(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		badRequest(c, "file is required")
		return
	}

	originalName := filepath.Base(strings.TrimSpace(fileHeader.Filename))
	if originalName == "" || originalName == "." || originalName == string(filepath.Separator) {
		badRequest(c, "invalid file name")
		return
	}

	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(originalName)))
	if _, exists := supportedDocumentExtensions[ext]; !exists {
		badRequest(c, "unsupported file type; only pdf/word documents are allowed")
		return
	}

	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		title = strings.TrimSpace(strings.TrimSuffix(originalName, filepath.Ext(originalName)))
	}
	if title == "" {
		title = originalName
	}

	snippet := strings.TrimSpace(c.PostForm("snippet"))
	updatedAt, err := normalizeUpdatedAt(c.PostForm("updatedAt"))
	if err != nil {
		badRequest(c, "updatedAt must be YYYY-MM-DD or RFC3339")
		return
	}

	documentID := "doc-" + primitive.NewObjectID().Hex()
	storageKey := documentStorageKey(documentID, ext)

	tempDir, err := os.MkdirTemp("", "radiofreq-document-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to prepare upload workspace"})
		return
	}
	defer os.RemoveAll(tempDir)

	tempPath := filepath.Join(tempDir, documentID+ext)
	if err := c.SaveUploadedFile(fileHeader, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to receive uploaded file"})
		return
	}

	extractedText, err := extractDocumentText(tempPath, h.Cfg.MarkItDownCommand)
	if err != nil {
		log.Printf("document text extraction failed for %s: %v", originalName, err)
		extractedText = buildFallbackDocumentContent(title, originalName, snippet)
		if snippet == "" {
			snippet = "全文提取失败，已使用文件名和标题建立基础索引。"
		}
	}

	if snippet == "" {
		snippet = buildSnippetFromExtractedText(extractedText, title)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	if err := h.uploadDocumentObject(ctx, storageKey, tempPath, ext); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to store uploaded file"})
		return
	}
	stat, err := os.Stat(tempPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to inspect uploaded file"})
		return
	}
	userID, _ := middleware.CurrentUserID(c)

	document := models.DocumentDoc{
		ID:          documentID,
		Title:       title,
		FileName:    originalName,
		Snippet:     snippet,
		UpdatedAt:   updatedAt,
		Content:     extractedText,
		StorageKey:  storageKey,
		FileSize:    stat.Size(),
		ContentType: documentContentType(tempPath, ext),
		UploadedBy:  userID,
		CreatedAt:   time.Now().UTC(),
	}

	if _, err := h.Cols.Documents.InsertOne(ctx, document); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create document"})
		return
	}

	c.JSON(http.StatusCreated, models.DocumentUploadResponse{
		ID:        document.ID,
		Title:     document.Title,
		FileName:  document.FileName,
		UpdatedAt: document.UpdatedAt,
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
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}

	baseURL := h.resolvePublicBaseURLFromRequest(c)
	expiresAt := time.Now().UTC().Add(time.Duration(h.Cfg.TempURLTTLMinutes) * time.Minute)
	downloadURL := h.buildTemporaryURLWithBaseURL(baseURL, document.ID, "download", expiresAt)

	var previewURL *string
	canPreview := false
	if isPDFFileName(document.FileName) {
		url := h.buildTemporaryURLWithBaseURL(baseURL, document.ID, "preview", expiresAt)
		previewURL = &url
		canPreview = true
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

func (h *Handler) queryDocumentsByRelevance(
	ctx context.Context,
	filter bson.M,
	keyword string,
	page int64,
	pageSize int64,
	scoreFunc func(document models.DocumentDoc, keyword string) int,
) (int64, []models.DocumentDoc, error) {
	documents, err := h.loadDocumentsByFilter(ctx, filter)
	if err != nil {
		return 0, nil, err
	}

	scored := make([]scoredDocument, 0, len(documents))
	for _, document := range documents {
		score := scoreFunc(document, keyword)
		if score <= 0 {
			continue
		}

		scored = append(scored, scoredDocument{Document: document, Score: score})
	}

	sortScoredDocuments(scored)

	sortedDocuments := make([]models.DocumentDoc, 0, len(scored))
	for _, item := range scored {
		sortedDocuments = append(sortedDocuments, item.Document)
	}

	total := int64(len(sortedDocuments))
	paged := paginateDocuments(sortedDocuments, page, pageSize)
	return total, paged, nil
}

func (h *Handler) loadDocumentsByFilter(ctx context.Context, filter bson.M) ([]models.DocumentDoc, error) {
	cursor, err := h.Cols.Documents.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	documents := make([]models.DocumentDoc, 0)
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, err
	}

	return documents, nil
}

func sortScoredDocuments(items []scoredDocument) {
	sort.Slice(items, func(i int, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}

		timeCmp := compareUpdatedAt(items[i].Document.UpdatedAt, items[j].Document.UpdatedAt)
		if timeCmp != 0 {
			return timeCmp > 0
		}

		return items[i].Document.ID < items[j].Document.ID
	})
}

func compareUpdatedAt(left string, right string) int {
	leftTime, leftOK := parseDocumentTime(left)
	rightTime, rightOK := parseDocumentTime(right)

	if leftOK && rightOK {
		if leftTime.After(rightTime) {
			return 1
		}
		if leftTime.Before(rightTime) {
			return -1
		}
		return 0
	}

	if left > right {
		return 1
	}
	if left < right {
		return -1
	}
	return 0
}

func parseDocumentTime(value string) (time.Time, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, false
	}

	layouts := []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed, true
		}
	}

	return time.Time{}, false
}

func paginateDocuments(documents []models.DocumentDoc, page int64, pageSize int64) []models.DocumentDoc {
	if len(documents) == 0 {
		return []models.DocumentDoc{}
	}

	start := int((page - 1) * pageSize)
	if start >= len(documents) {
		return []models.DocumentDoc{}
	}

	end := start + int(pageSize)
	if end > len(documents) {
		end = len(documents)
	}

	return documents[start:end]
}

func buildDocumentItems(documents []models.DocumentDoc) []models.DocumentItem {
	items := make([]models.DocumentItem, 0, len(documents))
	for _, document := range documents {
		items = append(items, models.DocumentItem{
			ID:        document.ID,
			Title:     document.Title,
			FileName:  document.FileName,
			Snippet:   document.Snippet,
			UpdatedAt: document.UpdatedAt,
		})
	}
	return items
}

func scoreTitleRelevance(title string, keyword string) int {
	return scoreTextRelevance(title, keyword, 320, 180, 140, 50)
}

func scoreFullTextRelevance(document models.DocumentDoc, keyword string) int {
	score := 0
	score += scoreTextRelevance(document.Title, keyword, 260, 140, 120, 45)
	score += scoreTextRelevance(document.FileName, keyword, 180, 100, 90, 30)
	score += scoreTextRelevance(document.Snippet, keyword, 110, 60, 70, 15)
	score += scoreTextRelevance(document.Content, keyword, 40, 20, 30, 4)
	return score
}

func scoreTextRelevance(text string, keyword string, exactBoost int, prefixBoost int, positionBase int, countWeight int) int {
	lowerText := strings.ToLower(strings.TrimSpace(text))
	lowerKeyword := strings.ToLower(strings.TrimSpace(keyword))
	if lowerText == "" || lowerKeyword == "" {
		return 0
	}

	position := strings.Index(lowerText, lowerKeyword)
	if position < 0 {
		return 0
	}

	score := 100
	if lowerText == lowerKeyword {
		score += exactBoost
	}
	if strings.HasPrefix(lowerText, lowerKeyword) {
		score += prefixBoost
	}

	positionScore := positionBase - position
	if positionScore < 1 {
		positionScore = 1
	}
	score += positionScore

	count := strings.Count(lowerText, lowerKeyword)
	score += count * countWeight

	return score
}

func normalizeUpdatedAt(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Now().UTC().Format("2006-01-02"), nil
	}

	if parsed, err := time.Parse("2006-01-02", trimmed); err == nil {
		return parsed.Format("2006-01-02"), nil
	}

	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return parsed.Format("2006-01-02"), nil
	}

	return "", fmt.Errorf("invalid updatedAt")
}

func isPDFFileName(fileName string) bool {
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(strings.TrimSpace(fileName))))
	return ext == ".pdf"
}

func activeDocumentFilter() bson.M {
	return bson.M{"deletedAt": bson.M{"$exists": false}}
}

func mergeDocumentFilter(filter bson.M) bson.M {
	merged := activeDocumentFilter()
	for key, value := range filter {
		merged[key] = value
	}
	return merged
}
