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
		if err := EnsureBootstrapData(ctx, cols); err != nil {
			return err
		}
		return exportDatabaseDump(ctx, cols, dataDir, dbName)
	}

	if err := ImportCSVData(ctx, cols, dataDir); err != nil {
		return err
	}
	if err := EnsureBootstrapData(ctx, cols); err != nil {
		return err
	}
	return exportDatabaseDump(ctx, cols, dataDir, dbName)
}

func importDatabaseDump(ctx context.Context, cols *db.Collections, dataDir string, dbName string) (bool, error) {
	dbDumpDir := filepath.Join(dataDir, "dbdump", dbName)
	if !dirExists(dbDumpDir) {
		return false, nil
	}

	collections := []dumpCollection{
		{Name: "users", Collection: cols.Users},
		{Name: "permission_groups", Collection: cols.PermissionGroups},
		{Name: "versions", Collection: cols.Versions},
		{Name: "regions", Collection: cols.Regions},
		{Name: "footnotes", Collection: cols.Footnotes},
		{Name: "allocations", Collection: cols.Allocations},
		{Name: "documents", Collection: cols.Documents},
		{Name: "search_histories", Collection: cols.Histories},
		{Name: "audit_logs", Collection: cols.AuditLogs},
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

func exportDatabaseDump(ctx context.Context, cols *db.Collections, dataDir string, dbName string) error {
	dbDumpDir := filepath.Join(dataDir, "dbdump", dbName)
	if err := os.MkdirAll(dbDumpDir, 0o755); err != nil {
		return fmt.Errorf("create dump dir: %w", err)
	}

	collections := []dumpCollection{
		{Name: "users", Collection: cols.Users},
		{Name: "permission_groups", Collection: cols.PermissionGroups},
		{Name: "versions", Collection: cols.Versions},
		{Name: "regions", Collection: cols.Regions},
		{Name: "footnotes", Collection: cols.Footnotes},
		{Name: "allocations", Collection: cols.Allocations},
		{Name: "documents", Collection: cols.Documents},
		{Name: "search_histories", Collection: cols.Histories},
		{Name: "audit_logs", Collection: cols.AuditLogs},
	}

	for _, item := range collections {
		cursor, err := item.Collection.Find(ctx, bson.M{})
		if err != nil {
			return fmt.Errorf("export %s: %w", item.Name, err)
		}

		payload := make([]byte, 0)
		for cursor.Next(ctx) {
			raw := cursor.Current
			payload = append(payload, raw...)
		}
		if err := cursor.Err(); err != nil {
			_ = cursor.Close(ctx)
			return fmt.Errorf("iterate %s: %w", item.Name, err)
		}
		if err := cursor.Close(ctx); err != nil {
			return fmt.Errorf("close %s cursor: %w", item.Name, err)
		}

		if err := os.WriteFile(filepath.Join(dbDumpDir, item.Name+".bson"), payload, 0o644); err != nil {
			return fmt.Errorf("write %s bson: %w", item.Name, err)
		}

		metadata := fmt.Sprintf(`{"indexes":[],"collectionName":"%s","type":"collection"}`+"\n", item.Name)
		if err := os.WriteFile(filepath.Join(dbDumpDir, item.Name+".metadata.json"), []byte(metadata), 0o644); err != nil {
			return fmt.Errorf("write %s metadata: %w", item.Name, err)
		}
	}

	prelude := `{"ServerVersion":"seed-export","ToolVersion":"radiofreq"}` + "\n"
	if err := os.WriteFile(filepath.Join(dbDumpDir, "prelude.json"), []byte(prelude), 0o644); err != nil {
		return fmt.Errorf("write dump prelude: %w", err)
	}

	return nil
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
