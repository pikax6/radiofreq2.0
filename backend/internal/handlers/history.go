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
	"radiofreq/backend/internal/middleware"
	"radiofreq/backend/internal/models"
)

var allowedHistoryTypes = map[string]struct{}{
	"frequency": {},
	"document":  {},
	"smart":     {},
}

func (h *Handler) GetSearchHistory(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	page := parsePage(c.Query("page"), 1)
	pageSize := clampPageSize(parsePage(c.Query("pageSize"), 20))

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	filter := bson.M{"userId": userID}
	total, err := h.Cols.Histories.CountDocuments(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to count history"})
		return
	}

	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(skip).
		SetLimit(pageSize)

	cursor, err := h.Cols.Histories.Find(ctx, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load history"})
		return
	}
	defer cursor.Close(ctx)

	historyItems := make([]models.SearchHistoryItem, 0)
	if err := cursor.All(ctx, &historyItems); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode history"})
		return
	}

	for idx := range historyItems {
		historyItems[idx].UserID = ""
	}

	c.JSON(http.StatusOK, models.SearchHistoryResponse{
		Items:    historyItems,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) AppendSearchHistory(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}

	var request models.SearchHistoryCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}

	historyType := strings.TrimSpace(request.Type)
	if _, exists := allowedHistoryTypes[historyType]; !exists {
		badRequest(c, "type must be one of frequency/document/smart")
		return
	}

	title := strings.TrimSpace(request.Title)
	if title == "" {
		badRequest(c, "title is required")
		return
	}

	payload := request.Payload
	if payload == nil {
		payload = map[string]any{}
	}

	now := time.Now().UTC()
	item := models.SearchHistoryItem{
		ID:        "h-" + primitive.NewObjectID().Hex(),
		UserID:    userID,
		Type:      historyType,
		Title:     title,
		CreatedAt: now,
		Payload:   payload,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	if _, err := h.Cols.Histories.InsertOne(ctx, item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to append history"})
		return
	}

	if err := h.trimHistoryToTen(ctx, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to trim history"})
		return
	}

	c.Status(http.StatusCreated)
}

func (h *Handler) trimHistoryToTen(ctx context.Context, userID string) error {
	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(10).
		SetProjection(bson.M{"_id": 1})

	cursor, err := h.Cols.Histories.Find(ctx, bson.M{"userId": userID}, opts)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	type deletionID struct {
		MongoID primitive.ObjectID `bson:"_id"`
	}

	removals := make([]deletionID, 0)
	if err := cursor.All(ctx, &removals); err != nil {
		return err
	}

	if len(removals) == 0 {
		return nil
	}

	ids := make([]primitive.ObjectID, 0, len(removals))
	for _, candidate := range removals {
		ids = append(ids, candidate.MongoID)
	}

	_, err = h.Cols.Histories.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": ids}})
	return err
}
