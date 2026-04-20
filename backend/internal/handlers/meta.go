package handlers

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

func (h *Handler) GetVersions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "effectiveDate", Value: 1}})
	cursor, err := h.Cols.Versions.Find(ctx, bson.M{}, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load versions"})
		return
	}
	defer cursor.Close(ctx)

	versions := make([]models.RegulationVersion, 0)
	if err := cursor.All(ctx, &versions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode versions"})
		return
	}

	c.JSON(http.StatusOK, versions)
}

func (h *Handler) GetRegions(c *gin.Context) {
	rawVersionIDs := strings.TrimSpace(c.Query("versionIds"))
	if rawVersionIDs == "" {
		badRequest(c, "versionIds is required")
		return
	}

	parts := strings.Split(rawVersionIDs, ",")
	versionIDs := make([]string, 0, len(parts))
	order := make(map[string]int, len(parts))
	for index, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		if _, exists := order[value]; !exists {
			order[value] = index
			versionIDs = append(versionIDs, value)
		}
	}

	if len(versionIDs) == 0 {
		badRequest(c, "versionIds is invalid")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	cursor, err := h.Cols.Regions.Find(ctx, bson.M{"versionId": bson.M{"$in": versionIDs}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load regions"})
		return
	}
	defer cursor.Close(ctx)

	regions := make([]models.FrequencyRegion, 0)
	if err := cursor.All(ctx, &regions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode regions"})
		return
	}

	sort.SliceStable(regions, func(i int, j int) bool {
		leftOrder := order[regions[i].VersionID]
		rightOrder := order[regions[j].VersionID]
		if leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		return regions[i].ID < regions[j].ID
	})

	c.JSON(http.StatusOK, regions)
}
