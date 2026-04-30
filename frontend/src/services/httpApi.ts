import type {
  DocumentAccessResponse,
  DocumentSearchRequest,
  DocumentSearchResponse,
  FrequencyRegion,
  FrequencyServiceOptionsResponse,
  FrequencyServiceSearchRequest,
  FrequencySearchRequest,
  FrequencySearchResponse,
  LoginRequest,
  LoginResponse,
  QueryHistoryItem,
  RegulationVersion,
  SearchHistoryCreateRequest,
  SearchHistoryResponse,
  SmartQueryRequest,
  SmartQueryResponse,
  UserProfile,
} from '@/types/domain'

const AUTH_STORAGE_KEY = 'radiofreq.auth'
const API_BASE_URL = (
  (import.meta.env.VITE_API_BASE_URL as string | undefined)?.trim() || 'http://localhost:8080/api/v1'
).replace(/\/+$/, '')

interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown
  token?: string
}

function getStoredToken(): string | null {
  if (typeof window === 'undefined') {
    return null
  }

  const raw = window.localStorage.getItem(AUTH_STORAGE_KEY)
  if (!raw) {
    return null
  }

  try {
    const parsed = JSON.parse(raw) as { token?: string }
    return typeof parsed.token === 'string' && parsed.token.trim() ? parsed.token : null
  } catch {
    return null
  }
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const url = `${API_BASE_URL}${path}`
  const headers = new Headers(options.headers)

  const token = options.token ?? getStoredToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  let body: BodyInit | undefined
  if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json')
    body = JSON.stringify(options.body)
  }

  const response = await fetch(url, {
    ...options,
    headers,
    body,
  })

  if (!response.ok) {
    let message = `HTTP ${response.status}`
    try {
      const errorPayload = (await response.json()) as { message?: string }
      if (errorPayload.message) {
        message = errorPayload.message
      }
    } catch {
      // noop
    }
    throw new Error(message)
  }

  if (response.status === 201 || response.status === 204) {
    return undefined as T
  }

  const text = await response.text()
  if (!text) {
    return undefined as T
  }

  return JSON.parse(text) as T
}

function toQuery(params: Record<string, string | number | boolean | undefined>): string {
  const search = new URLSearchParams()

  for (const [key, value] of Object.entries(params)) {
    if (value === undefined) {
      continue
    }
    search.set(key, String(value))
  }

  const query = search.toString()
  return query ? `?${query}` : ''
}

export const httpApi = {
  login(payload: LoginRequest): Promise<LoginResponse> {
    return request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: payload,
    })
  },

  getCurrentUser(token: string): Promise<UserProfile> {
    return request<UserProfile>('/auth/me', {
      method: 'GET',
      token,
    })
  },

  getVersions(): Promise<RegulationVersion[]> {
    return request<RegulationVersion[]>('/meta/versions')
  },

  getRegions(versionIds: string[]): Promise<FrequencyRegion[]> {
    return request<FrequencyRegion[]>(
      `/meta/regions${toQuery({
        versionIds: versionIds.join(','),
      })}`,
    )
  },

  searchFrequency(payload: FrequencySearchRequest): Promise<FrequencySearchResponse> {
    return request<FrequencySearchResponse>('/frequency/search', {
      method: 'POST',
      body: payload,
    })
  },

  getFrequencyServiceOptions(versionIds: string[], regionIds: string[]): Promise<FrequencyServiceOptionsResponse> {
    return request<FrequencyServiceOptionsResponse>(
      `/frequency/service-options${toQuery({
        versionIds: versionIds.join(','),
        regionIds: regionIds.join(','),
      })}`,
    )
  },

  searchFrequencyByService(payload: FrequencyServiceSearchRequest): Promise<FrequencySearchResponse> {
    return request<FrequencySearchResponse>('/frequency/search-by-service', {
      method: 'POST',
      body: payload,
    })
  },

  getFootnote(footnoteId: string, versionId: string): Promise<{ id: string; versionId: string; content: string }> {
    return request<{ id: string; versionId: string; content: string }>(
      `/frequency/footnotes/${encodeURIComponent(footnoteId)}${toQuery({ versionId })}`,
    )
  },

  searchDocuments(payload: DocumentSearchRequest): Promise<DocumentSearchResponse> {
    const page = payload.page ?? 1
    const pageSize = payload.pageSize ?? 20

    return request<DocumentSearchResponse>(
      `/documents/search${toQuery({
        keyword: payload.keyword,
        fullText: payload.fullText,
        page,
        pageSize,
      })}`,
    )
  },

  getDocumentAccess(documentId: string): Promise<DocumentAccessResponse> {
    return request<DocumentAccessResponse>(`/documents/${encodeURIComponent(documentId)}/access`)
  },

  askSmart(payload: SmartQueryRequest): Promise<SmartQueryResponse> {
    return request<SmartQueryResponse>('/smart/query', {
      method: 'POST',
      body: payload,
    })
  },

  getQueryHistory(page = 1, pageSize = 20): Promise<SearchHistoryResponse> {
    return request<SearchHistoryResponse>(
      `/search/history${toQuery({
        page,
        pageSize,
      })}`,
    )
  },

  appendHistory(item: SearchHistoryCreateRequest): Promise<void> {
    return request<void>('/search/history', {
      method: 'POST',
      body: item,
    })
  },

  // Compatibility helper for callsites still using full history item.
  appendHistoryItem(item: QueryHistoryItem): Promise<void> {
    return this.appendHistory({
      type: item.type,
      title: item.title,
      payload: item.payload,
    })
  },
}
