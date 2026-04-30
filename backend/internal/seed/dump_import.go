package seed

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"radiofreq/backend/internal/db"
)

type dumpCollection struct {
	Name       string
	Collection *mongo.Collection
}

// ImportSeedData imports from mongodump files first, then falls back to CSV.
func ImportSeedData(ctx context.Context, cols *db.Collections, dataDir string, dbName string) error {
	imported, err := importDatabaseDump(ctx, cols, dataDir, dbName)
	if err != nil {
		return err
	}
	if imported {
		return nil
	}

	return ImportCSVData(ctx, cols, dataDir)
}

func importDatabaseDump(ctx context.Context, cols *db.Collections, dataDir string, dbName string) (bool, error) {
	dbDumpDir := filepath.Join(dataDir, "dbdump", dbName)
	if !dirExists(dbDumpDir) {
		return false, nil
	}

	collections := []dumpCollection{
		{Name: "users", Collection: cols.Users},
		{Name: "versions", Collection: cols.Versions},
		{Name: "regions", Collection: cols.Regions},
		{Name: "footnotes", Collection: cols.Footnotes},
		{Name: "allocations", Collection: cols.Allocations},
		{Name: "documents", Collection: cols.Documents},
		{Name: "search_histories", Collection: cols.Histories},
	}

	if err := clearCollections(ctx, cols); err != nil {
		return false, err
	}

	for _, item := range collections {
		dumpPath := filepath.Join(dbDumpDir, item.Name+".bson")
		if !fileExists(dumpPath) {
			continue
		}

		docs, err := readBSONDocuments(dumpPath)
		if err != nil {
			return false, fmt.Errorf("read dump for %s: %w", item.Name, err)
		}

		if err := insertCollection(ctx, item.Collection, docs); err != nil {
			return false, fmt.Errorf("import dump for %s: %w", item.Name, err)
		}
	}

	if err := ensureIndexes(ctx, cols); err != nil {
		return false, err
	}

	return true, nil
}

func readBSONDocuments(path string) ([]any, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(payload) == 0 {
		return []any{}, nil
	}

	docs := make([]any, 0)
	offset := 0

	for offset < len(payload) {
		if len(payload[offset:]) < 4 {
			return nil, fmt.Errorf("invalid bson length header at byte %d", offset)
		}

		size := int(binary.LittleEndian.Uint32(payload[offset : offset+4]))
		if size <= 0 {
			return nil, fmt.Errorf("invalid bson size %d at byte %d", size, offset)
		}
		if offset+size > len(payload) {
			return nil, fmt.Errorf("truncated bson document at byte %d", offset)
		}

		raw := payload[offset : offset+size]
		var document bson.M
		if err := bson.Unmarshal(raw, &document); err != nil {
			return nil, fmt.Errorf("unmarshal bson document at byte %d: %w", offset, err)
		}

		docs = append(docs, document)
		offset += size
	}

	return docs, nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func DescribeSeedSource(dataDir string, dbName string) string {
	dbDumpDir := filepath.Join(dataDir, "dbdump", dbName)
	if dirExists(dbDumpDir) {
		return "database dump: " + strings.TrimSpace(dbDumpDir)
	}
	return "csv data: " + strings.TrimSpace(dataDir)
}
