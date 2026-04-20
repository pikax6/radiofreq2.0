package handlers

import (
	"context"
	"crypto/hmac"
	"net/http"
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
		c.JSON(http.StatusNotFound, gin.H{"message": "文档不存在"})
		return
	}

	if kind == "preview" {
		if document.PreviewURL == nil || strings.TrimSpace(*document.PreviewURL) == "" {
			c.JSON(http.StatusNotFound, gin.H{"message": "preview url not available"})
			return
		}
		c.Redirect(http.StatusFound, *document.PreviewURL)
		return
	}

	c.Redirect(http.StatusFound, document.DownloadURL)
}
