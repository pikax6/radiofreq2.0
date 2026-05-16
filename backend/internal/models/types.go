package models

import "time"

type UserDoc struct {
	ID          string    `bson:"id"`
	Username    string    `bson:"username"`
	Password    string    `bson:"password"`
	DisplayName string    `bson:"displayName"`
	Role        string    `bson:"role"`
	GroupIDs    []string  `bson:"groupIds"`
	Status      string    `bson:"status"`
	AvatarURL   *string   `bson:"avatarUrl,omitempty"`
	CreatedAt   time.Time `bson:"createdAt,omitempty"`
	UpdatedAt   time.Time `bson:"updatedAt,omitempty"`
}

type UserProfile struct {
	ID          string   `json:"id" bson:"id"`
	Username    string   `json:"username" bson:"username"`
	DisplayName string   `json:"displayName" bson:"displayName"`
	Role        string   `json:"role" bson:"role"`
	GroupIDs    []string `json:"groupIds" bson:"groupIds"`
	Status      string   `json:"status" bson:"status"`
	Permissions []string `json:"permissions" bson:"-"`
	AvatarURL   *string  `json:"avatarUrl" bson:"avatarUrl,omitempty"`
}

func (u UserDoc) ToProfile(permissions ...[]string) UserProfile {
	status := u.Status
	if status == "" {
		status = "active"
	}
	resolvedPermissions := []string{}
	if len(permissions) > 0 {
		resolvedPermissions = permissions[0]
	}
	return UserProfile{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		GroupIDs:    u.GroupIDs,
		Status:      status,
		Permissions: resolvedPermissions,
		AvatarURL:   u.AvatarURL,
	}
}

type PermissionGroupDoc struct {
	ID          string    `json:"id" bson:"id"`
	Name        string    `json:"name" bson:"name"`
	Description string    `json:"description" bson:"description"`
	Permissions []string  `json:"permissions" bson:"permissions"`
	BuiltIn     bool      `json:"builtIn" bson:"builtIn"`
	CreatedAt   time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt" bson:"updatedAt"`
}

type AuditLogDoc struct {
	ID         string         `json:"id" bson:"id"`
	ActorID    string         `json:"actorId" bson:"actorId"`
	ActorName  string         `json:"actorName" bson:"actorName"`
	Action     string         `json:"action" bson:"action"`
	Resource   string         `json:"resource" bson:"resource"`
	ResourceID string         `json:"resourceId" bson:"resourceId"`
	Payload    map[string]any `json:"payload" bson:"payload"`
	CreatedAt  time.Time      `json:"createdAt" bson:"createdAt"`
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

type FootnoteSearchItem struct {
	ID        string `json:"id"`
	VersionID string `json:"versionId"`
	Content   string `json:"content"`
}

type FootnoteSearchResponse struct {
	Items []FootnoteSearchItem `json:"items"`
}

type FootnoteRelatedFrequency struct {
	VersionID  string `json:"versionId"`
	RegionID   string `json:"regionId"`
	RegionName string `json:"regionName"`
	StartHz    int64  `json:"startHz"`
	EndHz      int64  `json:"endHz"`
	Label      string `json:"label"`
}

type FootnoteRelatedItem struct {
	ID                 string                     `json:"id"`
	VersionID          string                     `json:"versionId"`
	VersionName        string                     `json:"versionName"`
	Content            string                     `json:"content"`
	RelatedFrequencies []FootnoteRelatedFrequency `json:"relatedFrequencies"`
	RelatedFootnoteIDs []string                   `json:"relatedFootnoteIds"`
}

type FootnoteRelatedResponse struct {
	Items []FootnoteRelatedItem `json:"items"`
}
type DocumentDoc struct {
	ID          string     `json:"id" bson:"id"`
	Title       string     `json:"title" bson:"title"`
	FileName    string     `json:"fileName" bson:"fileName"`
	Snippet     string     `json:"snippet" bson:"snippet"`
	UpdatedAt   string     `json:"updatedAt" bson:"updatedAt"`
	Content     string     `json:"content" bson:"content"`
	StorageKey  string     `json:"-" bson:"storageKey"`
	FileSize    int64      `json:"fileSize" bson:"fileSize,omitempty"`
	ContentType string     `json:"contentType" bson:"contentType,omitempty"`
	UploadedBy  string     `json:"uploadedBy" bson:"uploadedBy,omitempty"`
	CreatedAt   time.Time  `json:"createdAt" bson:"createdAt,omitempty"`
	DeletedAt   *time.Time `json:"deletedAt" bson:"deletedAt,omitempty"`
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
