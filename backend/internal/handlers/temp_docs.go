package handlers

import (
	"context"
	"crypto/hmac"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"radiofreq/backend/internal/models"
)

func (h *Handler) ResolveTemporaryDocumentURL(c *gin.Context) {
	documentID := strings.TrimSpace(c.Param("documentId"))
	kind := strings.TrimSpace(c.Param("kind"))
	if documentID == "" || (kind != "preview" && kind != "download") {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid temporary url"})
		return
	}

	expUnix, err := strconv.ParseInt(strings.TrimSpace(c.Query("exp")), 10, 64)
	if err != nil || expUnix <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid expiration"})
		return
	}

	signature := strings.TrimSpace(c.Query("sig"))
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "missing signature"})
		return
	}

	if time.Now().UTC().Unix() > expUnix {
		c.JSON(http.StatusForbidden, gin.H{"message": "temporary url expired"})
		return
	}

	expected := h.signTemporaryURL(documentID, kind, expUnix)
	if !hmac.Equal([]byte(signature), []byte(expected)) {
		c.JSON(http.StatusForbidden, gin.H{"message": "invalid signature"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout())
	defer cancel()

	var document models.DocumentDoc
	if err := h.Cols.Documents.FindOne(ctx, bson.M{"id": documentID}).Decode(&document); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "document not found"})
		return
	}

	if resolvedPath, exists := h.resolveStoragePath(document.StoragePath); exists {
		fileName := filepath.Base(strings.TrimSpace(document.FileName))
		if fileName == "" {
			fileName = filepath.Base(resolvedPath)
		}

		if kind == "preview" {
			if !isPDFFileName(fileName) {
				c.JSON(http.StatusNotFound, gin.H{"message": "preview only supported for pdf"})
				return
			}

			c.Header("Content-Type", "application/pdf")
			c.Header("Content-Disposition", "inline; filename=\""+fileName+"\"")
			c.File(resolvedPath)
			return
		}

		c.FileAttachment(resolvedPath, fileName)
		return
	}

	if strings.TrimSpace(document.StoragePath) != "" &&
		strings.TrimSpace(document.DownloadURL) == "" &&
		(document.PreviewURL == nil || strings.TrimSpace(*document.PreviewURL) == "") {
		c.JSON(http.StatusGone, gin.H{"message": "uploaded file is missing on server; please re-upload"})
		return
	}

	if kind == "preview" {
		if document.PreviewURL != nil && strings.TrimSpace(*document.PreviewURL) != "" {
			c.Redirect(http.StatusFound, strings.TrimSpace(*document.PreviewURL))
			return
		}

		if isPDFFileName(document.FileName) && strings.TrimSpace(document.DownloadURL) != "" {
			c.Redirect(http.StatusFound, strings.TrimSpace(document.DownloadURL))
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"message": "preview url not available"})
		return
	}

	downloadURL := strings.TrimSpace(document.DownloadURL)
	if downloadURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"message": "download url not available"})
		return
	}

	c.Redirect(http.StatusFound, downloadURL)
}

func (h *Handler) resolveStoragePath(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}

	resolved := trimmed
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(h.Cfg.CSVDir, resolved)
	}

	if _, err := os.Stat(resolved); err != nil {
		return "", false
	}

	return resolved, true
}
