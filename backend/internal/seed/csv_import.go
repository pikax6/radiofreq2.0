package seed

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"radiofreq/backend/internal/db"
	"radiofreq/backend/internal/models"
)

const (
	customFootnoteFile   = "23年划分注脚.csv"
	customAllocationFile = "2023无线电频率划分_全地区.csv"
	customVersionID      = "v2023"
	customVersionName    = "无线电频率划分规定（2023）"
	customEffectiveDate  = "2023-01-01"
)

var footnoteSplitPattern = regexp.MustCompile(`[,，;；\s]+`)

type custom2023VersionMeta struct {
	ID            string
	Name          string
	EffectiveDate string
}

func ImportCSVData(ctx context.Context, cols *db.Collections, csvDir string) error {
	users, err := readUsers(filepath.Join(csvDir, "users.csv"))
	if err != nil {
		return err
	}

	documents, err := readDocuments(filepath.Join(csvDir, "documents.csv"))
	if err != nil {
		return err
	}

	versions, regions, footnotes, allocations, err := loadSpectrumData(csvDir)
	if err != nil {
		return err
	}

	if err := replaceCollection(ctx, cols.Users, toAnySlice(users)); err != nil {
		return err
	}
	if err := replaceCollection(ctx, cols.Versions, toAnySlice(versions)); err != nil {
		return err
	}
	if err := replaceCollection(ctx, cols.Regions, toAnySlice(regions)); err != nil {
		return err
	}
	if err := replaceCollection(ctx, cols.Footnotes, toAnySlice(footnotes)); err != nil {
		return err
	}
	if err := replaceCollection(ctx, cols.Allocations, toAnySlice(allocations)); err != nil {
		return err
	}
	if err := replaceCollection(ctx, cols.Documents, toAnySlice(documents)); err != nil {
		return err
	}

	if err := ensureIndexes(ctx, cols); err != nil {
		return err
	}

	return nil
}

func loadSpectrumData(csvDir string) (
	[]models.RegulationVersion,
	[]models.FrequencyRegion,
	[]models.FootnoteDoc,
	[]models.FrequencyAllocationDoc,
	error,
) {
	customFootnotePath := filepath.Join(csvDir, customFootnoteFile)
	customAllocationPath := filepath.Join(csvDir, customAllocationFile)

	if fileExists(customFootnotePath) && fileExists(customAllocationPath) {
		return readCustomSpectrum2023(
			customFootnotePath,
			customAllocationPath,
			resolveCustom2023VersionMeta(csvDir),
		)
	}

	versions, err := readVersions(filepath.Join(csvDir, "versions.csv"))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	regions, err := readRegions(filepath.Join(csvDir, "regions.csv"))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	footnotes, err := readFootnotes(filepath.Join(csvDir, "footnotes.csv"))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	allocations, err := readAllocations(filepath.Join(csvDir, "allocations.csv"))
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return versions, regions, footnotes, allocations, nil
}

func readCustomSpectrum2023(footnotePath string, allocationPath string, versionMeta custom2023VersionMeta) (
	[]models.RegulationVersion,
	[]models.FrequencyRegion,
	[]models.FootnoteDoc,
	[]models.FrequencyAllocationDoc,
	error,
) {
	footnoteRows, err := readCSVRecords(footnotePath)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	footnoteContent := make(map[string]string, len(footnoteRows))
	for _, row := range footnoteRows {
		id := strings.TrimSpace(row["脚注编码"])
		if id == "" {
			continue
		}
		content := strings.TrimSpace(row["具体内容"])
		if content == "" {
			content = "脚注内容暂缺"
		}
		footnoteContent[id] = content
	}

	allocationRows, err := readCSVRecords(allocationPath)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	type allocationAgg struct {
		RegionID   string
		StartHz    int64
		EndHz      int64
		Primary    map[string]map[string]struct{}
		Secondary  map[string]map[string]struct{}
		PrimaryOrd []string
		SecondOrd  []string
	}

	regionIDByName := make(map[string]string)
	regionOrder := make([]string, 0)
	aggMap := make(map[string]*allocationAgg)

	for index, row := range allocationRows {
		rowNum := index + 2

		regionName := strings.TrimSpace(row["地区"])
		if regionName == "" {
			continue
		}

		regionID, exists := regionIDByName[regionName]
		if !exists {
			regionID = fmt.Sprintf("r2023-%03d", len(regionOrder)+1)
			regionIDByName[regionName] = regionID
			regionOrder = append(regionOrder, regionName)
		}

		startHz, endHz, err := parseRangeHz(row["频率范围"], row["单位"])
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("row %d: %w", rowNum, err)
		}

		serviceName := strings.TrimSpace(row["服务文本"])
		if serviceName == "" {
			continue
		}

		isPrimary := strings.TrimSpace(row["是否为主要业务"]) == "是"
		footnoteIDs := parseFootnoteIDs(row["注脚"])
		for _, id := range footnoteIDs {
			if _, ok := footnoteContent[id]; !ok {
				footnoteContent[id] = "脚注内容暂缺"
			}
		}

		aggKey := fmt.Sprintf("%s|%d|%d", regionID, startHz, endHz)
		agg, found := aggMap[aggKey]
		if !found {
			agg = &allocationAgg{
				RegionID:  regionID,
				StartHz:   startHz,
				EndHz:     endHz,
				Primary:   make(map[string]map[string]struct{}),
				Secondary: make(map[string]map[string]struct{}),
			}
			aggMap[aggKey] = agg
		}

		if isPrimary {
			if _, ok := agg.Primary[serviceName]; !ok {
				agg.Primary[serviceName] = make(map[string]struct{})
				agg.PrimaryOrd = append(agg.PrimaryOrd, serviceName)
			}
			for _, id := range footnoteIDs {
				agg.Primary[serviceName][id] = struct{}{}
			}
		} else {
			if _, ok := agg.Secondary[serviceName]; !ok {
				agg.Secondary[serviceName] = make(map[string]struct{})
				agg.SecondOrd = append(agg.SecondOrd, serviceName)
			}
			for _, id := range footnoteIDs {
				agg.Secondary[serviceName][id] = struct{}{}
			}
		}
	}

	versions := []models.RegulationVersion{
		{
			ID:            versionMeta.ID,
			Name:          versionMeta.Name,
			EffectiveDate: versionMeta.EffectiveDate,
		},
	}

	regions := make([]models.FrequencyRegion, 0, len(regionOrder))
	for _, regionName := range regionOrder {
		regions = append(regions, models.FrequencyRegion{
			ID:        regionIDByName[regionName],
			VersionID: versionMeta.ID,
			Name:      regionName,
		})
	}

	regionIndex := make(map[string]int, len(regionOrder))
	for idx, regionName := range regionOrder {
		regionIndex[regionIDByName[regionName]] = idx
	}

	aggs := make([]*allocationAgg, 0, len(aggMap))
	for _, agg := range aggMap {
		aggs = append(aggs, agg)
	}

	sort.Slice(aggs, func(i int, j int) bool {
		li := regionIndex[aggs[i].RegionID]
		lj := regionIndex[aggs[j].RegionID]
		if li != lj {
			return li < lj
		}
		if aggs[i].StartHz != aggs[j].StartHz {
			return aggs[i].StartHz < aggs[j].StartHz
		}
		return aggs[i].EndHz < aggs[j].EndHz
	})

	allocations := make([]models.FrequencyAllocationDoc, 0, len(aggs))
	for idx, agg := range aggs {
		allocations = append(allocations, models.FrequencyAllocationDoc{
			ID:                   fmt.Sprintf("%s-%s-%d-%d-%d", versionMeta.ID, agg.RegionID, agg.StartHz, agg.EndHz, idx),
			VersionID:            versionMeta.ID,
			RegionID:             agg.RegionID,
			StartHz:              agg.StartHz,
			EndHz:                agg.EndHz,
			PrimaryServices:      buildServiceLines(agg.PrimaryOrd, agg.Primary),
			SecondaryServices:    buildServiceLines(agg.SecondOrd, agg.Secondary),
			StandaloneFootnoteID: []string{},
		})
	}

	footnoteIDs := make([]string, 0, len(footnoteContent))
	for id := range footnoteContent {
		footnoteIDs = append(footnoteIDs, id)
	}
	sort.Strings(footnoteIDs)

	footnotes := make([]models.FootnoteDoc, 0, len(footnoteIDs))
	for _, id := range footnoteIDs {
		footnotes = append(footnotes, models.FootnoteDoc{
			ID:        id,
			VersionID: versionMeta.ID,
			Content:   footnoteContent[id],
		})
	}

	return versions, regions, footnotes, allocations, nil
}

func resolveCustom2023VersionMeta(csvDir string) custom2023VersionMeta {
	meta := custom2023VersionMeta{
		ID:            customVersionID,
		Name:          customVersionName,
		EffectiveDate: customEffectiveDate,
	}

	records, err := readCSVRecords(filepath.Join(csvDir, "versions.csv"))
	if err != nil {
		return meta
	}

	for _, record := range records {
		name := strings.TrimSpace(record["name"])
		if !strings.Contains(name, "2023") {
			continue
		}

		if id := strings.TrimSpace(record["id"]); id != "" {
			meta.ID = id
		}
		if name != "" {
			meta.Name = name
		}
		if effectiveDate := strings.TrimSpace(record["effectiveDate"]); effectiveDate != "" {
			meta.EffectiveDate = effectiveDate
		}
		break
	}

	return meta
}

func buildServiceLines(order []string, services map[string]map[string]struct{}) []models.FrequencyServiceLine {
	result := make([]models.FrequencyServiceLine, 0, len(order))
	for _, name := range order {
		notesSet := services[name]
		noteIDs := make([]string, 0, len(notesSet))
		for id := range notesSet {
			noteIDs = append(noteIDs, id)
		}
		sort.Strings(noteIDs)

		result = append(result, models.FrequencyServiceLine{
			Name:        name,
			FootnoteIDs: noteIDs,
		})
	}
	return result
}

func parseRangeHz(rangeValue string, unitValue string) (int64, int64, error) {
	rawRange := strings.ReplaceAll(strings.TrimSpace(rangeValue), " ", "")
	parts := strings.Split(rawRange, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid range format: %s", rangeValue)
	}

	start, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("parse range start %s: %w", parts[0], err)
	}
	end, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("parse range end %s: %w", parts[1], err)
	}

	multiplier, err := unitMultiplier(unitValue)
	if err != nil {
		return 0, 0, err
	}

	startHz := int64(math.Round(start * multiplier))
	endHz := int64(math.Round(end * multiplier))
	if startHz >= endHz {
		return 0, 0, fmt.Errorf("invalid converted hz range: %d-%d", startHz, endHz)
	}

	return startHz, endHz, nil
}

func unitMultiplier(unitValue string) (float64, error) {
	switch strings.ToLower(strings.TrimSpace(unitValue)) {
	case "khz":
		return 1_000, nil
	case "mhz":
		return 1_000_000, nil
	case "ghz":
		return 1_000_000_000, nil
	default:
		return 0, fmt.Errorf("unsupported unit: %s", unitValue)
	}
}

func parseFootnoteIDs(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "无" {
		return []string{}
	}

	parts := footnoteSplitPattern.Split(trimmed, -1)
	set := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		id := strings.TrimSpace(part)
		if id == "" || id == "无" {
			continue
		}
		set[id] = struct{}{}
	}

	result := make([]string, 0, len(set))
	for id := range set {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func replaceCollection(ctx context.Context, collection *mongo.Collection, docs []any) error {
	if _, err := collection.DeleteMany(ctx, bson.M{}); err != nil {
		return fmt.Errorf("clear collection %s: %w", collection.Name(), err)
	}

	if len(docs) == 0 {
		return nil
	}

	if _, err := collection.InsertMany(ctx, docs); err != nil {
		return fmt.Errorf("insert collection %s: %w", collection.Name(), err)
	}

	return nil
}

func ensureIndexes(ctx context.Context, cols *db.Collections) error {
	if _, err := cols.Users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("create users index: %w", err)
	}

	if _, err := cols.Documents.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "title", Value: "text"},
			{Key: "snippet", Value: "text"},
			{Key: "content", Value: "text"},
			{Key: "fileName", Value: "text"},
		},
	}); err != nil {
		return fmt.Errorf("create documents text index: %w", err)
	}

	if _, err := cols.Histories.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}},
	}); err != nil {
		return fmt.Errorf("create histories index: %w", err)
	}

	if _, err := cols.Regions.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "versionId", Value: 1}, {Key: "id", Value: 1}},
	}); err != nil {
		return fmt.Errorf("create regions index: %w", err)
	}

	if _, err := cols.Allocations.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "versionId", Value: 1}, {Key: "regionId", Value: 1}, {Key: "startHz", Value: 1}, {Key: "endHz", Value: 1}},
	}); err != nil {
		return fmt.Errorf("create allocations index: %w", err)
	}
	if _, err := cols.Footnotes.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "versionId", Value: 1}, {Key: "id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("create footnotes index: %w", err)
	}

	return nil
}

func readUsers(path string) ([]models.UserDoc, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.UserDoc, 0, len(records))
	for _, record := range records {
		result = append(result, models.UserDoc{
			ID:          record["id"],
			Username:    record["username"],
			Password:    record["password"],
			DisplayName: record["displayName"],
			Role:        record["role"],
			AvatarURL:   nullableString(record["avatarUrl"]),
		})
	}

	return result, nil
}

func readVersions(path string) ([]models.RegulationVersion, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.RegulationVersion, 0, len(records))
	for _, record := range records {
		result = append(result, models.RegulationVersion{
			ID:            record["id"],
			Name:          record["name"],
			EffectiveDate: record["effectiveDate"],
		})
	}

	return result, nil
}

func readRegions(path string) ([]models.FrequencyRegion, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.FrequencyRegion, 0, len(records))
	for _, record := range records {
		result = append(result, models.FrequencyRegion{
			ID:        record["id"],
			VersionID: record["versionId"],
			Name:      record["name"],
		})
	}

	return result, nil
}

func readFootnotes(path string) ([]models.FootnoteDoc, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.FootnoteDoc, 0, len(records))
	for _, record := range records {
		versionID := strings.TrimSpace(record["versionId"])
		if versionID == "" {
			return nil, fmt.Errorf("footnote %s missing versionId", record["id"])
		}

		result = append(result, models.FootnoteDoc{
			ID:        record["id"],
			VersionID: versionID,
			Content:   record["content"],
		})
	}

	return result, nil
}

func readAllocations(path string) ([]models.FrequencyAllocationDoc, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.FrequencyAllocationDoc, 0, len(records))
	for _, record := range records {
		startHz, err := parseInt64(record["startHz"], "startHz")
		if err != nil {
			return nil, err
		}
		endHz, err := parseInt64(record["endHz"], "endHz")
		if err != nil {
			return nil, err
		}

		primary := make([]models.FrequencyServiceLine, 0)
		if raw := strings.TrimSpace(record["primaryServices"]); raw != "" {
			if err := json.Unmarshal([]byte(raw), &primary); err != nil {
				return nil, fmt.Errorf("parse primaryServices of allocation %s: %w", record["id"], err)
			}
		}

		secondary := make([]models.FrequencyServiceLine, 0)
		if raw := strings.TrimSpace(record["secondaryServices"]); raw != "" {
			if err := json.Unmarshal([]byte(raw), &secondary); err != nil {
				return nil, fmt.Errorf("parse secondaryServices of allocation %s: %w", record["id"], err)
			}
		}

		standalone := make([]string, 0)
		if raw := strings.TrimSpace(record["standaloneFootnoteIds"]); raw != "" {
			if err := json.Unmarshal([]byte(raw), &standalone); err != nil {
				return nil, fmt.Errorf("parse standaloneFootnoteIds of allocation %s: %w", record["id"], err)
			}
		}

		result = append(result, models.FrequencyAllocationDoc{
			ID:                   record["id"],
			VersionID:            record["versionId"],
			RegionID:             record["regionId"],
			StartHz:              startHz,
			EndHz:                endHz,
			PrimaryServices:      primary,
			SecondaryServices:    secondary,
			StandaloneFootnoteID: standalone,
		})
	}

	return result, nil
}

func readDocuments(path string) ([]models.DocumentDoc, error) {
	records, err := readCSVRecords(path)
	if err != nil {
		return nil, err
	}

	result := make([]models.DocumentDoc, 0, len(records))
	for _, record := range records {
		result = append(result, models.DocumentDoc{
			ID:          record["id"],
			Title:       record["title"],
			FileName:    record["fileName"],
			Snippet:     record["snippet"],
			UpdatedAt:   record["updatedAt"],
			PreviewURL:  nullableString(record["previewUrl"]),
			DownloadURL: record["downloadUrl"],
			Content:     record["content"],
		})
	}

	return result, nil
}

func readCSVRecords(path string) ([]map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv %s: %w", path, err)
	}

	if len(rows) == 0 {
		return []map[string]string{}, nil
	}

	headers := make([]string, len(rows[0]))
	for index, header := range rows[0] {
		clean := strings.TrimSpace(header)
		if index == 0 {
			clean = strings.TrimPrefix(clean, "\ufeff")
		}
		headers[index] = clean
	}

	records := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}

		record := make(map[string]string, len(headers))
		for index, header := range headers {
			if header == "" {
				continue
			}
			if index < len(row) {
				record[header] = strings.TrimSpace(row[index])
			} else {
				record[header] = ""
			}
		}
		records = append(records, record)
	}

	return records, nil
}

func parseInt64(value string, field string) (int64, error) {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", field, err)
	}
	return parsed, nil
}

func nullableString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func toAnySlice[T any](values []T) []any {
	result := make([]any, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}
