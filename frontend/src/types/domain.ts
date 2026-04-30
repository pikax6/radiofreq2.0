export interface UserProfile {
  id: string
  username: string
  displayName: string
  role: string
  avatarUrl?: string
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

export interface FrequencyHistoryPayload {
  versionIds: string[]
  regionIds: string[]
  startHz: number
  endHz: number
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
  payload: FrequencyHistoryPayload | DocumentHistoryPayload | SmartHistoryPayload
}

