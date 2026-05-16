export interface UserProfile {
  id: string
  username: string
  displayName: string
  role: string
  groupIds: string[]
  status: string
  permissions: string[]
  avatarUrl?: string
}

export interface PermissionGroup {
  id: string
  name: string
  description: string
  permissions: string[]
  builtIn: boolean
  createdAt: string
  updatedAt: string
}

export interface AdminListResponse<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
}

export interface AuditLogItem {
  id: string
  actorId: string
  actorName: string
  action: string
  resource: string
  resourceId: string
  payload: Record<string, unknown>
  createdAt: string
}
export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: UserProfile
}

export interface RegulationVersion {
  id: string
  name: string
  effectiveDate: string
}

export interface FrequencyRegion {
  id: string
  versionId: string
  name: string
}

export interface FrequencyServiceLine {
  name: string
  footnoteIds: string[]
}

export interface FrequencyAllocationCard {
  id: string
  startHz: number
  endHz: number
  primaryServices: FrequencyServiceLine[]
  secondaryServices: FrequencyServiceLine[]
  standaloneFootnoteIds: string[]
}

export interface FrequencySearchColumn {
  columnId: string
  versionId: string
  regionId: string
  label: string
  cards: FrequencyAllocationCard[]
}

export interface FrequencySearchRequest {
  versionIds: string[]
  regionIds: string[]
  startHz: number
  endHz: number
}

export type FrequencyServiceMatchMode = 'any' | 'all'

export interface FrequencyServiceOptionsResponse {
  primaryServiceNames: string[]
  secondaryServiceNames: string[]
}

export interface FrequencyServiceSearchRequest {
  versionIds: string[]
  regionIds: string[]
  primaryServiceNames: string[]
  secondaryServiceNames: string[]
  matchMode: FrequencyServiceMatchMode
}

export interface FrequencySearchResponse {
  columns: FrequencySearchColumn[]
  footnotes: Record<string, Record<string, string>>
}

export interface FootnoteSearchItem {
  id: string
  versionId: string
  content: string
}

export interface FootnoteSearchResponse {
  items: FootnoteSearchItem[]
}

export interface FootnoteRelatedFrequency {
  versionId: string
  regionId: string
  regionName: string
  startHz: number
  endHz: number
  label: string
}

export interface FootnoteRelatedItem {
  id: string
  versionId: string
  versionName: string
  content: string
  relatedFrequencies: FootnoteRelatedFrequency[]
  relatedFootnoteIds: string[]
}

export interface FootnoteRelatedResponse {
  items: FootnoteRelatedItem[]
}
export interface FrequencyHistoryPayload {
  versionIds: string[]
  regionIds: string[]
  startHz: number
  endHz: number
}

export interface FrequencyServiceHistoryPayload {
  versionIds: string[]
  regionIds: string[]
  primaryServiceNames: string[]
  secondaryServiceNames: string[]
  matchMode: FrequencyServiceMatchMode
}

export interface FootnoteSearchHistoryPayload {
  versionId: string
  keyword: string
}

export interface FootnoteRelationHistoryPayload {
  footnoteId: string
}

export interface DocumentHistoryPayload {
  keyword: string
  fullText: boolean
}

export interface SmartHistoryPayload {
  prompt: string
}

export type QueryHistoryItem =
  | {
      id: string
      type: 'frequency'
      title: string
      createdAt: string
      payload: FrequencyHistoryPayload
    }
  | {
      id: string
      type: 'frequency-service'
      title: string
      createdAt: string
      payload: FrequencyServiceHistoryPayload
    }
  | {
      id: string
      type: 'footnote'
      title: string
      createdAt: string
      payload: FootnoteSearchHistoryPayload
    }
  | {
      id: string
      type: 'footnote-relations'
      title: string
      createdAt: string
      payload: FootnoteRelationHistoryPayload
    }
  | {
      id: string
      type: 'document'
      title: string
      createdAt: string
      payload: DocumentHistoryPayload
    }
  | {
      id: string
      type: 'smart'
      title: string
      createdAt: string
      payload: SmartHistoryPayload
    }

export interface DocumentSearchRequest {
  keyword: string
  fullText: boolean
  page?: number
  pageSize?: number
}

export interface DocumentSearchResult {
  id: string
  title: string
  fileName: string
  snippet: string
  updatedAt: string
  previewUrl?: string
  downloadUrl: string
}

export interface DocumentSearchResponse {
  items: DocumentSearchResult[]
  total: number
  page: number
  pageSize: number
}

export interface DocumentAccessResponse {
  documentId: string
  fileName: string
  canPreview: boolean
  previewUrl?: string
  downloadUrl: string
}

export interface SmartQueryRequest {
  prompt: string
  context?: string[]
}

export interface SmartQueryResponse {
  answer: string
}

export interface ChatMessage {
  role: 'user' | 'assistant'
  content: string
  timestamp: string
}

export interface SearchHistoryResponse {
  items: QueryHistoryItem[]
  total: number
  page: number
  pageSize: number
}

export interface SearchHistoryCreateRequest {
  type: QueryHistoryItem['type']
  title: string
  payload:
    | FrequencyHistoryPayload
    | FrequencyServiceHistoryPayload
    | FootnoteSearchHistoryPayload
    | FootnoteRelationHistoryPayload
    | DocumentHistoryPayload
    | SmartHistoryPayload
}






export interface AdminDocumentItem extends DocumentSearchResult {
  content: string
  storageKey?: string
  fileSize?: number
  contentType?: string
  uploadedBy?: string
  createdAt?: string
  deletedAt?: string
}
