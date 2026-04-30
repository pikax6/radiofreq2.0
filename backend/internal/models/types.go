package models

import "time"

type UserDoc struct {
	ID          string  `bson:"id"`
	Username    string  `bson:"username"`
	Password    string  `bson:"password"`
	DisplayName string  `bson:"displayName"`
	Role        string  `bson:"role"`
	AvatarURL   *string `bson:"avatarUrl,omitempty"`
}

type UserProfile struct {
	ID          string  `json:"id" bson:"id"`
	Username    string  `json:"username" bson:"username"`
	DisplayName string  `json:"displayName" bson:"displayName"`
	Role        string  `json:"role" bson:"role"`
	AvatarURL   *string `json:"avatarUrl" bson:"avatarUrl,omitempty"`
}

func (u UserDoc) ToProfile() UserProfile {
	return UserProfile{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		AvatarURL:   u.AvatarURL,
	}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  UserProfile `json:"user"`
}

type RegulationVersion struct {
	ID            string `json:"id" bson:"id"`
	Name          string `json:"name" bson:"name"`
	EffectiveDate string `json:"effectiveDate" bson:"effectiveDate"`
}

type FrequencyRegion struct {
	ID        string `json:"id" bson:"id"`
	VersionID string `json:"versionId" bson:"versionId"`
	Name      string `json:"name" bson:"name"`
}

type FrequencyServiceLine struct {
	Name        string   `json:"name" bson:"name"`
	FootnoteIDs []string `json:"footnoteIds" bson:"footnoteIds"`
}

type FrequencyAllocationDoc struct {
	ID                   string                 `json:"id" bson:"id"`
	VersionID            string                 `json:"versionId" bson:"versionId"`
	RegionID             string                 `json:"regionId" bson:"regionId"`
	StartHz              int64                  `json:"startHz" bson:"startHz"`
	EndHz                int64                  `json:"endHz" bson:"endHz"`
	PrimaryServices      []FrequencyServiceLine `json:"primaryServices" bson:"primaryServices"`
	SecondaryServices    []FrequencyServiceLine `json:"secondaryServices" bson:"secondaryServices"`
	StandaloneFootnoteID []string               `json:"standaloneFootnoteIds" bson:"standaloneFootnoteIds"`
}

type FrequencyAllocationCard struct {
	ID                   string                 `json:"id"`
	StartHz              int64                  `json:"startHz"`
	EndHz                int64                  `json:"endHz"`
	PrimaryServices      []FrequencyServiceLine `json:"primaryServices"`
	SecondaryServices    []FrequencyServiceLine `json:"secondaryServices"`
	StandaloneFootnoteID []string               `json:"standaloneFootnoteIds"`
}

type FrequencySearchRequest struct {
	VersionIDs []string `json:"versionIds"`
	RegionIDs  []string `json:"regionIds"`
	StartHz    int64    `json:"startHz"`
	EndHz      int64    `json:"endHz"`
}

type FrequencyServiceOptionsResponse struct {
	PrimaryServiceNames   []string `json:"primaryServiceNames"`
	SecondaryServiceNames []string `json:"secondaryServiceNames"`
}

type FrequencyServiceSearchRequest struct {
	VersionIDs            []string `json:"versionIds"`
	RegionIDs             []string `json:"regionIds"`
	PrimaryServiceNames   []string `json:"primaryServiceNames"`
	SecondaryServiceNames []string `json:"secondaryServiceNames"`
	MatchMode             string   `json:"matchMode"`
}

type FrequencySearchColumn struct {
	ColumnID  string                    `json:"columnId"`
	VersionID string                    `json:"versionId"`
	RegionID  string                    `json:"regionId"`
	Label     string                    `json:"label"`
	Cards     []FrequencyAllocationCard `json:"cards"`
}

type FrequencySearchResponse struct {
	Columns   []FrequencySearchColumn      `json:"columns"`
	Footnotes map[string]map[string]string `json:"footnotes"`
}

type FootnoteDoc struct {
	ID        string `json:"id" bson:"id"`
	VersionID string `json:"versionId" bson:"versionId"`
	Content   string `json:"content" bson:"content"`
}

type FootnoteResponse struct {
	ID        string `json:"id"`
	VersionID string `json:"versionId"`
	Content   string `json:"content"`
}

type DocumentDoc struct {
	ID          string  `json:"id" bson:"id"`
	Title       string  `json:"title" bson:"title"`
	FileName    string  `json:"fileName" bson:"fileName"`
	Snippet     string  `json:"snippet" bson:"snippet"`
	UpdatedAt   string  `json:"updatedAt" bson:"updatedAt"`
	PreviewURL  *string `json:"previewUrl" bson:"previewUrl,omitempty"`
	DownloadURL string  `json:"downloadUrl" bson:"downloadUrl"`
	Content     string  `json:"content" bson:"content"`
	StoragePath string  `json:"-" bson:"storagePath,omitempty"`
}

type DocumentItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	FileName    string  `json:"fileName"`
	Snippet     string  `json:"snippet"`
	UpdatedAt   string  `json:"updatedAt"`
	PreviewURL  *string `json:"previewUrl"`
	DownloadURL string  `json:"downloadUrl"`
}

type DocumentSearchResponse struct {
	Items    []DocumentItem `json:"items"`
	Total    int64          `json:"total"`
	Page     int64          `json:"page"`
	PageSize int64          `json:"pageSize"`
}

type DocumentAccessResponse struct {
	DocumentID  string  `json:"documentId"`
	FileName    string  `json:"fileName"`
	CanPreview  bool    `json:"canPreview"`
	PreviewURL  *string `json:"previewUrl"`
	DownloadURL string  `json:"downloadUrl"`
}

type DocumentUploadResponse struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	FileName  string `json:"fileName"`
	UpdatedAt string `json:"updatedAt"`
}

type SmartQueryRequest struct {
	Prompt  string   `json:"prompt"`
	Context []string `json:"context"`
}

type SmartQueryResponse struct {
	Answer string `json:"answer"`
}

type SearchHistoryCreateRequest struct {
	Type    string         `json:"type"`
	Title   string         `json:"title"`
	Payload map[string]any `json:"payload"`
}

type SearchHistoryItem struct {
	ID        string         `json:"id" bson:"id"`
	UserID    string         `json:"-" bson:"userId"`
	Type      string         `json:"type" bson:"type"`
	Title     string         `json:"title" bson:"title"`
	CreatedAt time.Time      `json:"createdAt" bson:"createdAt"`
	Payload   map[string]any `json:"payload" bson:"payload"`
}

type SearchHistoryResponse struct {
	Items    []SearchHistoryItem `json:"items"`
	Total    int64               `json:"total"`
	Page     int64               `json:"page"`
	PageSize int64               `json:"pageSize"`
}
