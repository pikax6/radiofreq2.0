package handlers

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/models"
)

var footnoteIDTextPattern = regexp.MustCompile(`[A-Za-z0-9]+(?:\.[A-Za-z0-9]+)+[A-Za-z0-9]*`)

func (h *Handler) SearchFootnotes(c *gin.Context) {
	versionID := strings.TrimSpace(c.Query("versionId"))
	if versionID == "" {
		badRequest(c, "versionId is required")
		return
	}

	keyword := strings.TrimSpace(c.Query("keyword"))
	filter := bson.M{"versionId": versionID}
	if keyword != "" {
		pattern := regexp.QuoteMeta(keyword)
		filter["$or"] = []bson.M{
			{"id": keyword},
			{"content": primitive.Regex{Pattern: pattern, Options: "i"}},
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	cursor, err := h.Cols.Footnotes.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "id", Value: 1}}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search footnotes"})
		return
	}
	defer cursor.Close(ctx)

	footnotes := make([]models.FootnoteDoc, 0)
	if err := cursor.All(ctx, &footnotes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode footnotes"})
		return
	}

	items := make([]models.FootnoteSearchItem, 0, len(footnotes))
	for _, footnote := range footnotes {
		items = append(items, models.FootnoteSearchItem{
			ID:        footnote.ID,
			VersionID: footnote.VersionID,
			Content:   footnote.Content,
		})
	}

	c.JSON(http.StatusOK, models.FootnoteSearchResponse{Items: items})
}

func (h *Handler) SearchFootnoteRelations(c *gin.Context) {
	footnoteID := strings.TrimSpace(c.Query("footnoteId"))
	if footnoteID == "" {
		badRequest(c, "footnoteId is required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	cursor, err := h.Cols.Footnotes.Find(ctx, bson.M{"id": footnoteID}, options.Find().SetSort(bson.D{{Key: "versionId", Value: 1}}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search footnotes"})
		return
	}
	defer cursor.Close(ctx)

	footnotes := make([]models.FootnoteDoc, 0)
	if err := cursor.All(ctx, &footnotes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode footnotes"})
		return
	}

	if len(footnotes) == 0 {
		c.JSON(http.StatusOK, models.FootnoteRelatedResponse{Items: []models.FootnoteRelatedItem{}})
		return
	}

	versionIDs := make([]string, 0, len(footnotes))
	for _, footnote := range footnotes {
		versionIDs = append(versionIDs, footnote.VersionID)
	}

	versionMap, err := h.loadVersionsMap(ctx, versionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load versions"})
		return
	}

	regionMap, err := h.loadRegionsMapByVersions(ctx, versionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load regions"})
		return
	}

	frequencyMap, err := h.loadRelatedFrequencies(ctx, footnoteID, versionIDs, regionMap)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load related frequencies"})
		return
	}

	footnoteIDsByVersion, err := h.loadFootnoteIDSetByVersion(ctx, versionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load related footnotes"})
		return
	}

	reverseReferences, err := h.loadReverseFootnoteReferences(ctx, footnoteID, versionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load reverse references"})
		return
	}

	items := make([]models.FootnoteRelatedItem, 0, len(footnotes))
	for _, footnote := range footnotes {
		versionName := footnote.VersionID
		if version, exists := versionMap[footnote.VersionID]; exists {
			versionName = version.Name
		}

		relatedIDs := extractKnownFootnoteIDs(footnote.Content, footnoteIDsByVersion[footnote.VersionID])
		for id := range reverseReferences[footnote.VersionID] {
			relatedIDs[id] = struct{}{}
		}
		delete(relatedIDs, footnote.ID)

		items = append(items, models.FootnoteRelatedItem{
			ID:                 footnote.ID,
			VersionID:          footnote.VersionID,
			VersionName:        versionName,
			Content:            footnote.Content,
			RelatedFrequencies: frequencyMap[footnote.VersionID],
			RelatedFootnoteIDs: mapKeysToSortedList(relatedIDs),
		})
	}

	c.JSON(http.StatusOK, models.FootnoteRelatedResponse{Items: items})
}

func (h *Handler) loadRegionsMapByVersions(ctx context.Context, versionIDs []string) (map[string]models.FrequencyRegion, error) {
	cursor, err := h.Cols.Regions.Find(ctx, bson.M{"versionId": bson.M{"$in": versionIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	regions := make([]models.FrequencyRegion, 0)
	if err := cursor.All(ctx, &regions); err != nil {
		return nil, err
	}

	result := make(map[string]models.FrequencyRegion, len(regions))
	for _, region := range regions {
		result[region.ID] = region
	}
	return result, nil
}

func (h *Handler) loadRelatedFrequencies(ctx context.Context, footnoteID string, versionIDs []string, regionMap map[string]models.FrequencyRegion) (map[string][]models.FootnoteRelatedFrequency, error) {
	filter := bson.M{
		"versionId": bson.M{"$in": versionIDs},
		"$or": []bson.M{
			{"primaryServices.footnoteIds": footnoteID},
			{"secondaryServices.footnoteIds": footnoteID},
			{"standaloneFootnoteIds": footnoteID},
		},
	}

	cursor, err := h.Cols.Allocations.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "versionId", Value: 1}, {Key: "startHz", Value: 1}, {Key: "endHz", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	allocations := make([]models.FrequencyAllocationDoc, 0)
	if err := cursor.All(ctx, &allocations); err != nil {
		return nil, err
	}

	result := make(map[string][]models.FootnoteRelatedFrequency, len(versionIDs))
	for _, allocation := range allocations {
		region := regionMap[allocation.RegionID]
		regionName := region.Name
		label := formatFrequencyRangeForAPI(allocation.StartHz, allocation.EndHz)
		if regionName != "" {
			label += "[" + regionName + "]"
		}

		result[allocation.VersionID] = append(result[allocation.VersionID], models.FootnoteRelatedFrequency{
			VersionID:  allocation.VersionID,
			RegionID:   allocation.RegionID,
			RegionName: regionName,
			StartHz:    allocation.StartHz,
			EndHz:      allocation.EndHz,
			Label:      label,
		})
	}
	return result, nil
}

func (h *Handler) loadFootnoteIDSetByVersion(ctx context.Context, versionIDs []string) (map[string]map[string]struct{}, error) {
	cursor, err := h.Cols.Footnotes.Find(ctx, bson.M{"versionId": bson.M{"$in": versionIDs}}, options.Find().SetProjection(bson.M{"id": 1, "versionId": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	footnotes := make([]models.FootnoteDoc, 0)
	if err := cursor.All(ctx, &footnotes); err != nil {
		return nil, err
	}

	result := make(map[string]map[string]struct{}, len(versionIDs))
	for _, footnote := range footnotes {
		if _, exists := result[footnote.VersionID]; !exists {
			result[footnote.VersionID] = make(map[string]struct{})
		}
		result[footnote.VersionID][footnote.ID] = struct{}{}
	}
	return result, nil
}

func (h *Handler) loadReverseFootnoteReferences(ctx context.Context, footnoteID string, versionIDs []string) (map[string]map[string]struct{}, error) {
	cursor, err := h.Cols.Footnotes.Find(ctx, bson.M{
		"versionId": bson.M{"$in": versionIDs},
		"content":   primitive.Regex{Pattern: regexp.QuoteMeta(footnoteID), Options: "i"},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	footnotes := make([]models.FootnoteDoc, 0)
	if err := cursor.All(ctx, &footnotes); err != nil {
		return nil, err
	}

	result := make(map[string]map[string]struct{}, len(versionIDs))
	for _, footnote := range footnotes {
		if _, exists := result[footnote.VersionID]; !exists {
			result[footnote.VersionID] = make(map[string]struct{})
		}
		result[footnote.VersionID][footnote.ID] = struct{}{}
	}
	return result, nil
}

func extractKnownFootnoteIDs(content string, knownIDs map[string]struct{}) map[string]struct{} {
	result := make(map[string]struct{})
	for _, candidate := range footnoteIDTextPattern.FindAllString(content, -1) {
		if _, exists := knownIDs[candidate]; exists {
			result[candidate] = struct{}{}
		}
	}
	return result
}

func formatFrequencyRangeForAPI(startHz int64, endHz int64) string {
	return formatHzAutoForAPI(startHz) + " - " + formatHzAutoForAPI(endHz)
}

func formatHzAutoForAPI(valueHz int64) string {
	type unitCandidate struct {
		unit   string
		factor int64
	}

	candidates := []unitCandidate{
		{unit: "GHz", factor: 1_000_000_000},
		{unit: "MHz", factor: 1_000_000},
		{unit: "kHz", factor: 1_000},
	}

	for _, candidate := range candidates {
		if valueHz >= candidate.factor {
			value := float64(valueHz) / float64(candidate.factor)
			return strings.TrimRight(strings.TrimRight(formatFloatForAPI(value), "0"), ".") + " " + candidate.unit
		}
	}
	return formatFloatForAPI(float64(valueHz)) + " Hz"
}

func formatFloatForAPI(value float64) string {
	formatted := strconvFormatFloat(value)
	return formatted
}

func strconvFormatFloat(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", value), "0"), ".")
}
