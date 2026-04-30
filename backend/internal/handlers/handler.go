package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"radiofreq/backend/internal/config"
	"radiofreq/backend/internal/db"
)

type Handler struct {
	Cols *db.Collections
	Cfg  config.Config
}

func New(cols *db.Collections, cfg config.Config) *Handler {
	return &Handler{Cols: cols, Cfg: cfg}
}

func requestTimeout() time.Duration {
	return 8 * time.Second
}

func parsePage(queryValue string, fallback int64) int64 {
	value := strings.TrimSpace(queryValue)
	if value == "" {
		return fallback
	}

	var parsed int64
	_, err := fmt.Sscanf(value, "%d", &parsed)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func clampPageSize(size int64) int64 {
	if size <= 0 {
		return 20
	}
	if size > 100 {
		return 100
	}
	return size
}

func (h *Handler) signTemporaryURL(documentID string, kind string, expUnix int64) string {
	payload := fmt.Sprintf("%s|%s|%d", documentID, kind, expUnix)
	mac := hmac.New(sha256.New, []byte(h.Cfg.JWTSecret))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (h *Handler) buildTemporaryURL(documentID string, kind string, expireAt time.Time) string {
	return h.buildTemporaryURLWithBaseURL(h.Cfg.PublicBaseURL, documentID, kind, expireAt)
}

func (h *Handler) buildTemporaryURLWithBaseURL(baseURL string, documentID string, kind string, expireAt time.Time) string {
	normalizedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if normalizedBase == "" {
		normalizedBase = strings.TrimRight(strings.TrimSpace(h.Cfg.PublicBaseURL), "/")
	}

	expUnix := expireAt.Unix()
	sig := h.signTemporaryURL(documentID, kind, expUnix)
	return fmt.Sprintf("%s/temp/documents/%s/%s?exp=%d&sig=%s", normalizedBase, documentID, kind, expUnix, sig)
}

func (h *Handler) resolvePublicBaseURLFromRequest(c *gin.Context) string {
	proto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto"))
	if proto == "" {
		if c.Request.TLS != nil {
			proto = "https"
		} else {
			proto = "http"
		}
	}

	host := strings.TrimSpace(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(c.Request.Host)
	}

	if host == "" {
		return strings.TrimRight(strings.TrimSpace(h.Cfg.PublicBaseURL), "/")
	}

	return fmt.Sprintf("%s://%s", proto, host)
}

func badRequest(c *gin.Context, message string) {
	c.JSON(400, gin.H{"message": message})
}
