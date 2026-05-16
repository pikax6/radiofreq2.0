package handlers

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"radiofreq/backend/internal/models"
)

func (h *Handler) s3Client() (*minio.Client, error) {
	endpoint := strings.TrimSpace(h.Cfg.S3Endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("S3_ENDPOINT is required")
	}

	if parsed, err := url.Parse(endpoint); err == nil && parsed.Host != "" {
		endpoint = parsed.Host
	}

	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(h.Cfg.S3AccessKey, h.Cfg.S3SecretKey, ""),
		Secure: h.Cfg.S3UseSSL,
		Region: h.Cfg.S3Region,
	})
}

func (h *Handler) ensureDocumentBucket(ctx context.Context, client *minio.Client) error {
	bucket := strings.TrimSpace(h.Cfg.S3Bucket)
	if bucket == "" {
		return fmt.Errorf("S3_BUCKET is required")
	}

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	return client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: h.Cfg.S3Region})
}

func documentStorageKey(documentID string, ext string) string {
	return "documents/" + documentID + strings.ToLower(ext)
}

func documentContentType(filePath string, ext string) string {
	if contentType := mime.TypeByExtension(ext); contentType != "" {
		return contentType
	}

	file, err := os.Open(filePath)
	if err != nil {
		return "application/octet-stream"
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, _ := file.Read(buffer)
	if n == 0 {
		return "application/octet-stream"
	}
	return http.DetectContentType(buffer[:n])
}

func (h *Handler) uploadDocumentObject(ctx context.Context, key string, filePath string, ext string) error {
	client, err := h.s3Client()
	if err != nil {
		return err
	}
	if err := h.ensureDocumentBucket(ctx, client); err != nil {
		return err
	}

	stat, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = client.PutObject(ctx, h.Cfg.S3Bucket, key, file, stat.Size(), minio.PutObjectOptions{
		ContentType: documentContentType(filePath, ext),
	})
	return err
}

func (h *Handler) getDocumentObject(ctx context.Context, key string) (*minio.Object, error) {
	client, err := h.s3Client()
	if err != nil {
		return nil, err
	}
	return client.GetObject(ctx, h.Cfg.S3Bucket, key, minio.GetObjectOptions{})
}

func (h *Handler) deleteDocumentObject(ctx context.Context, key string) error {
	client, err := h.s3Client()
	if err != nil {
		return err
	}
	return client.RemoveObject(ctx, h.Cfg.S3Bucket, key, minio.RemoveObjectOptions{})
}

func (h *Handler) extractDocumentTextFromS3(ctx context.Context, document models.DocumentDoc) (string, error) {
	object, err := h.getDocumentObject(ctx, strings.TrimSpace(document.StorageKey))
	if err != nil {
		return "", err
	}
	defer object.Close()

	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(document.FileName)))
	tempFile, err := os.CreateTemp("", "radiofreq-reextract-*"+ext)
	if err != nil {
		return "", err
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	if _, err := io.Copy(tempFile, object); err != nil {
		_ = tempFile.Close()
		return "", err
	}
	if err := tempFile.Close(); err != nil {
		return "", err
	}

	return extractDocumentText(tempPath, h.Cfg.MarkItDownCommand)
}

func safeDownloadName(fileName string, fallbackPath string) string {
	name := filepath.Base(strings.TrimSpace(fileName))
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = filepath.Base(fallbackPath)
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "document"
	}
	return name
}
