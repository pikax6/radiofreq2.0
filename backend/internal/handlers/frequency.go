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

const (
	serviceMatchModeAny = "any"
	serviceMatchModeAll = "all"
)

func (h *Handler) SearchFrequency(c *gin.Context) {
	var request models.FrequencySearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}

	if request.StartHz <= 0 || request.EndHz <= 0 || request.StartHz >= request.EndHz {
		badRequest(c, "startHz and endHz are invalid")
		return
	}

	if len(request.VersionIDs) == 0 || len(request.RegionIDs) == 0 {
		badRequest(c, "versionIds and regionIds are required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	versionMap, err := h.loadVersionsMap(ctx, request.VersionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load versions"})
		return
	}
	if len(versionMap) != len(request.VersionIDs) {
		badRequest(c, "versionIds contains unknown version")
		return
	}

	regions, err := h.loadSelectedRegions(ctx, request.VersionIDs, request.RegionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load regions"})
		return
	}

	if len(regions) == 0 {
		c.JSON(http.StatusOK, models.FrequencySearchResponse{
			Columns:   []models.FrequencySearchColumn{},
			Footnotes: map[string]map[string]string{},
		})
		return
	}

	regionOrder := make(map[string]int, len(request.RegionIDs))
	for i, id := range request.RegionIDs {
		regionOrder[id] = i
	}
	versionOrder := make(map[string]int, len(request.VersionIDs))
	for i, id := range request.VersionIDs {
		versionOrder[id] = i
	}

	sort.SliceStable(regions, func(i int, j int) bool {
		leftVersion := versionOrder[regions[i].VersionID]
		rightVersion := versionOrder[regions[j].VersionID]
		if leftVersion != rightVersion {
			return leftVersion < rightVersion
		}
		return regionOrder[regions[i].ID] < regionOrder[regions[j].ID]
	})

	columns := make([]models.FrequencySearchColumn, 0, len(regions))
	footnoteIDSetByVersion := make(map[string]map[string]struct{}, len(request.VersionIDs))

	for _, region := range regions {
		filter := bson.M{
			"versionId": region.VersionID,
			"regionId":  region.ID,
			"startHz":   bson.M{"$lt": request.EndHz},
			"endHz":     bson.M{"$gt": request.StartHz},
		}

		opts := options.Find().SetSort(bson.D{{Key: "startHz", Value: 1}, {Key: "endHz", Value: 1}})
		cursor, err := h.Cols.Allocations.Find(ctx, filter, opts)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search allocations"})
			return
		}

		allocations := make([]models.FrequencyAllocationDoc, 0)
		if err := cursor.All(ctx, &allocations); err != nil {
			cursor.Close(ctx)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode allocations"})
			return
		}
		cursor.Close(ctx)

		cards := make([]models.FrequencyAllocationCard, 0, len(allocations))
		for _, allocation := range allocations {
			cards = append(cards, models.FrequencyAllocationCard{
				ID:                   allocation.ID,
				StartHz:              allocation.StartHz,
				EndHz:                allocation.EndHz,
				PrimaryServices:      allocation.PrimaryServices,
				SecondaryServices:    allocation.SecondaryServices,
				StandaloneFootnoteID: allocation.StandaloneFootnoteID,
			})

			versionSet, exists := footnoteIDSetByVersion[region.VersionID]
			if !exists {
				versionSet = make(map[string]struct{})
				footnoteIDSetByVersion[region.VersionID] = versionSet
			}
			collectFootnoteIDs(versionSet, allocation)
		}

		versionName := region.VersionID
		if version, exists := versionMap[region.VersionID]; exists {
			versionName = version.Name
		}

		columns = append(columns, models.FrequencySearchColumn{
			ColumnID:  region.VersionID + ":" + region.ID,
			VersionID: region.VersionID,
			RegionID:  region.ID,
			Label:     versionName + " · " + region.Name,
			Cards:     cards,
		})
	}

	footnotes, err := h.loadFootnotesMap(ctx, footnoteIDSetByVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load footnotes"})
		return
	}

	response := models.FrequencySearchResponse{
		Columns:   columns,
		Footnotes: footnotes,
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetFrequencyServiceOptions(c *gin.Context) {
	versionIDs := splitAndNormalizeCSV(c.Query("versionIds"))
	regionIDs := splitAndNormalizeCSV(c.Query("regionIds"))

	if len(versionIDs) == 0 || len(regionIDs) == 0 {
		badRequest(c, "versionIds and regionIds are required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	versionMap, err := h.loadVersionsMap(ctx, versionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load versions"})
		return
	}
	if len(versionMap) != len(versionIDs) {
		badRequest(c, "versionIds contains unknown version")
		return
	}

	regions, err := h.loadSelectedRegions(ctx, versionIDs, regionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load regions"})
		return
	}

	if len(regions) == 0 {
		c.JSON(http.StatusOK, models.FrequencyServiceOptionsResponse{
			PrimaryServiceNames:   []string{},
			SecondaryServiceNames: []string{},
		})
		return
	}

	orConditions := make([]bson.M, 0, len(regions))
	for _, region := range regions {
		orConditions = append(orConditions, bson.M{
			"versionId": region.VersionID,
			"regionId":  region.ID,
		})
	}

	cursor, err := h.Cols.Allocations.Find(
		ctx,
		bson.M{"$or": orConditions},
		options.Find().SetProjection(bson.M{
			"primaryServices":   1,
			"secondaryServices": 1,
		}),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load services"})
		return
	}
	defer cursor.Close(ctx)

	allocations := make([]models.FrequencyAllocationDoc, 0)
	if err := cursor.All(ctx, &allocations); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode services"})
		return
	}

	primarySet := make(map[string]struct{})
	secondarySet := make(map[string]struct{})
	for _, allocation := range allocations {
		for _, service := range allocation.PrimaryServices {
			name := strings.TrimSpace(service.Name)
			if name == "" {
				continue
			}
			primarySet[name] = struct{}{}
		}
		for _, service := range allocation.SecondaryServices {
			name := strings.TrimSpace(service.Name)
			if name == "" {
				continue
			}
			secondarySet[name] = struct{}{}
		}
	}

	primaryNames := mapKeysToSortedList(primarySet)
	secondaryNames := mapKeysToSortedList(secondarySet)

	c.JSON(http.StatusOK, models.FrequencyServiceOptionsResponse{
		PrimaryServiceNames:   primaryNames,
		SecondaryServiceNames: secondaryNames,
	})
}

func (h *Handler) SearchFrequencyByService(c *gin.Context) {
	var request models.FrequencyServiceSearchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}

	request.VersionIDs = normalizeStringList(request.VersionIDs)
	request.RegionIDs = normalizeStringList(request.RegionIDs)
	request.PrimaryServiceNames = normalizeStringList(request.PrimaryServiceNames)
	request.SecondaryServiceNames = normalizeStringList(request.SecondaryServiceNames)
	matchMode := strings.ToLower(strings.TrimSpace(request.MatchMode))

	if len(request.VersionIDs) == 0 || len(request.RegionIDs) == 0 {
		badRequest(c, "versionIds and regionIds are required")
		return
	}

	if len(request.PrimaryServiceNames) == 0 && len(request.SecondaryServiceNames) == 0 {
		badRequest(c, "at least one selected service is required")
		return
	}

	if matchMode == "" {
		matchMode = serviceMatchModeAny
	}
	if matchMode != serviceMatchModeAny && matchMode != serviceMatchModeAll {
		badRequest(c, "matchMode must be any or all")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	versionMap, err := h.loadVersionsMap(ctx, request.VersionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load versions"})
		return
	}
	if len(versionMap) != len(request.VersionIDs) {
		badRequest(c, "versionIds contains unknown version")
		return
	}

	regions, err := h.loadSelectedRegions(ctx, request.VersionIDs, request.RegionIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load regions"})
		return
	}

	if len(regions) == 0 {
		c.JSON(http.StatusOK, models.FrequencySearchResponse{
			Columns:   []models.FrequencySearchColumn{},
			Footnotes: map[string]map[string]string{},
		})
		return
	}

	regionOrder := make(map[string]int, len(request.RegionIDs))
	for i, id := range request.RegionIDs {
		regionOrder[id] = i
	}
	versionOrder := make(map[string]int, len(request.VersionIDs))
	for i, id := range request.VersionIDs {
		versionOrder[id] = i
	}

	sort.SliceStable(regions, func(i int, j int) bool {
		leftVersion := versionOrder[regions[i].VersionID]
		rightVersion := versionOrder[regions[j].VersionID]
		if leftVersion != rightVersion {
			return leftVersion < rightVersion
		}
		return regionOrder[regions[i].ID] < regionOrder[regions[j].ID]
	})

	serviceFilter := buildServiceQueryFilter(
		request.PrimaryServiceNames,
		request.SecondaryServiceNames,
		matchMode,
	)

	columns := make([]models.FrequencySearchColumn, 0, len(regions))
	footnoteIDSetByVersion := make(map[string]map[string]struct{}, len(request.VersionIDs))

	for _, region := range regions {
		filter := bson.M{
			"versionId": region.VersionID,
			"regionId":  region.ID,
		}
		for key, value := range serviceFilter {
			filter[key] = value
		}

		opts := options.Find().SetSort(bson.D{{Key: "startHz", Value: 1}, {Key: "endHz", Value: 1}})
		cursor, err := h.Cols.Allocations.Find(ctx, filter, opts)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to search allocations"})
			return
		}

		allocations := make([]models.FrequencyAllocationDoc, 0)
		if err := cursor.All(ctx, &allocations); err != nil {
			cursor.Close(ctx)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to decode allocations"})
			return
		}
		cursor.Close(ctx)

		cards := make([]models.FrequencyAllocationCard, 0, len(allocations))
		for _, allocation := range allocations {
			cards = append(cards, models.FrequencyAllocationCard{
				ID:                   allocation.ID,
				StartHz:              allocation.StartHz,
				EndHz:                allocation.EndHz,
				PrimaryServices:      allocation.PrimaryServices,
				SecondaryServices:    allocation.SecondaryServices,
				StandaloneFootnoteID: allocation.StandaloneFootnoteID,
			})

			versionSet, exists := footnoteIDSetByVersion[region.VersionID]
			if !exists {
				versionSet = make(map[string]struct{})
				footnoteIDSetByVersion[region.VersionID] = versionSet
			}
			collectFootnoteIDs(versionSet, allocation)
		}

		versionName := region.VersionID
		if version, exists := versionMap[region.VersionID]; exists {
			versionName = version.Name
		}

		columns = append(columns, models.FrequencySearchColumn{
			ColumnID:  region.VersionID + ":" + region.ID,
			VersionID: region.VersionID,
			RegionID:  region.ID,
			Label:     versionName + " 路 " + region.Name,
			Cards:     cards,
		})
	}

	footnotes, err := h.loadFootnotesMap(ctx, footnoteIDSetByVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load footnotes"})
		return
	}

	response := models.FrequencySearchResponse{
		Columns:   columns,
		Footnotes: footnotes,
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetFootnote(c *gin.Context) {
	footnoteID := strings.TrimSpace(c.Param("footnoteId"))
	if footnoteID == "" {
		badRequest(c, "footnoteId is required")
		return
	}

	versionID := strings.TrimSpace(c.Query("versionId"))
	if versionID == "" {
		badRequest(c, "versionId is required")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	versionCount, err := h.Cols.Versions.CountDocuments(ctx, bson.M{"id": versionID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to validate version"})
		return
	}
	if versionCount == 0 {
		badRequest(c, "versionId is invalid")
		return
	}

	var footnote models.FootnoteDoc
	if err := h.Cols.Footnotes.FindOne(ctx, bson.M{"id": footnoteID, "versionId": versionID}).Decode(&footnote); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "footnote not found"})
		return
	}

	c.JSON(http.StatusOK, models.FootnoteResponse{
		ID:        footnote.ID,
		VersionID: footnote.VersionID,
		Content:   footnote.Content,
	})
}

func splitAndNormalizeCSV(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}
	}
	return normalizeStringList(strings.Split(trimmed, ","))
}

func normalizeStringList(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized := strings.TrimSpace(value)
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	return result
}

func mapKeysToSortedList(source map[string]struct{}) []string {
	result := make([]string, 0, len(source))
	for key := range source {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}

func buildServiceQueryFilter(primaryNames []string, secondaryNames []string, matchMode string) bson.M {
	filter := bson.M{}

	if matchMode == serviceMatchModeAny {
		orConditions := make([]bson.M, 0, 2)
		if len(primaryNames) > 0 {
			orConditions = append(orConditions, bson.M{"primaryServices.name": bson.M{"$in": primaryNames}})
		}
		if len(secondaryNames) > 0 {
			orConditions = append(orConditions, bson.M{"secondaryServices.name": bson.M{"$in": secondaryNames}})
		}
		if len(orConditions) > 0 {
			filter["$or"] = orConditions
		}
		return filter
	}

	if len(primaryNames) > 0 {
		filter["primaryServices.name"] = bson.M{"$all": primaryNames}
	}
	if len(secondaryNames) > 0 {
		filter["secondaryServices.name"] = bson.M{"$all": secondaryNames}
	}

	return filter
}

func (h *Handler) loadVersionsMap(ctx context.Context, versionIDs []string) (map[string]models.RegulationVersion, error) {
	cursor, err := h.Cols.Versions.Find(ctx, bson.M{"id": bson.M{"$in": versionIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	versions := make([]models.RegulationVersion, 0)
	if err := cursor.All(ctx, &versions); err != nil {
		return nil, err
	}

	result := make(map[string]models.RegulationVersion, len(versions))
	for _, version := range versions {
		result[version.ID] = version
	}
	return result, nil
}

func (h *Handler) loadSelectedRegions(ctx context.Context, versionIDs []string, regionIDs []string) ([]models.FrequencyRegion, error) {
	filter := bson.M{
		"versionId": bson.M{"$in": versionIDs},
		"id":        bson.M{"$in": regionIDs},
	}

	cursor, err := h.Cols.Regions.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	regions := make([]models.FrequencyRegion, 0)
	if err := cursor.All(ctx, &regions); err != nil {
		return nil, err
	}

	return regions, nil
}

func collectFootnoteIDs(store map[string]struct{}, allocation models.FrequencyAllocationDoc) {
	for _, service := range allocation.PrimaryServices {
		for _, footnoteID := range service.FootnoteIDs {
			if footnoteID != "" {
				store[footnoteID] = struct{}{}
			}
		}
	}

	for _, service := range allocation.SecondaryServices {
		for _, footnoteID := range service.FootnoteIDs {
			if footnoteID != "" {
				store[footnoteID] = struct{}{}
			}
		}
	}

	for _, footnoteID := range allocation.StandaloneFootnoteID {
		if footnoteID != "" {
			store[footnoteID] = struct{}{}
		}
	}
}

func (h *Handler) loadFootnotesMap(ctx context.Context, footnoteSetByVersion map[string]map[string]struct{}) (map[string]map[string]string, error) {
	if len(footnoteSetByVersion) == 0 {
		return map[string]map[string]string{}, nil
	}

	orConditions := make([]bson.M, 0, len(footnoteSetByVersion))
	result := make(map[string]map[string]string, len(footnoteSetByVersion))
	missing := make(map[string]map[string]struct{}, len(footnoteSetByVersion))

	for versionID, idSet := range footnoteSetByVersion {
		if len(idSet) == 0 {
			result[versionID] = map[string]string{}
			continue
		}

		ids := make([]string, 0, len(idSet))
		missingSet := make(map[string]struct{}, len(idSet))
		for id := range idSet {
			ids = append(ids, id)
			missingSet[id] = struct{}{}
		}

		result[versionID] = make(map[string]string, len(ids))
		missing[versionID] = missingSet
		orConditions = append(orConditions, bson.M{
			"versionId": versionID,
			"id":        bson.M{"$in": ids},
		})
	}

	if len(orConditions) == 0 {
		return result, nil
	}

	cursor, err := h.Cols.Footnotes.Find(ctx, bson.M{"$or": orConditions})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	footnotes := make([]models.FootnoteDoc, 0)
	if err := cursor.All(ctx, &footnotes); err != nil {
		return nil, err
	}

	for _, footnote := range footnotes {
		versionMap, exists := result[footnote.VersionID]
		if !exists {
			versionMap = map[string]string{}
			result[footnote.VersionID] = versionMap
		}
		versionMap[footnote.ID] = footnote.Content
		if versionMissing, ok := missing[footnote.VersionID]; ok {
			delete(versionMissing, footnote.ID)
		}
	}

	for versionID, versionMissing := range missing {
		versionMap := result[versionID]
		for id := range versionMissing {
			versionMap[id] = "脚注内容暂缺"
		}
	}

	return result, nil
}
