import type {
  DocumentAccessResponse,
  DocumentSearchRequest,
  DocumentSearchResponse,
  FrequencyAllocationCard,
  FrequencyRegion,
  FrequencySearchRequest,
  FrequencySearchResponse,
  FrequencyServiceMatchMode,
  FrequencyServiceOptionsResponse,
  FrequencyServiceSearchRequest,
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

interface UserAccount {
  username: string
  password: string
  user: UserProfile
}

interface MockDocument {
  id: string
  title: string
  fileName: string
  snippet: string
  updatedAt: string
  previewUrl?: string
  downloadUrl: string
  content: string
}

type AllocationSeed = Omit<FrequencyAllocationCard, 'id'>

const USER_ACCOUNTS: UserAccount[] = [
  {
    username: 'inspector01',
    password: 'radio123',
    user: {
      id: 'u-inspector-01',
      username: 'inspector01',
      displayName: '监管用户 李明',
      role: '监管机构用户',
      groupIds: ['viewer'],
      status: 'active',
      permissions: ['document:view'],
    },
  },
  {
    username: 'agency_demo',
    password: 'agency123',
    user: {
      id: 'u-agency-01',
      username: 'agency_demo',
      displayName: '机构用户 演示账号',
      role: '机构用户',
      groupIds: ['viewer'],
      status: 'active',
      permissions: ['document:view'],
    },
  },
]

const VERSIONS: RegulationVersion[] = [
  { id: 'v2020', name: '无线电频率划分规定（2020）', effectiveDate: '2020-01-01' },
  { id: 'v2024', name: '无线电频率划分规定（2024）', effectiveDate: '2024-07-01' },
]

const REGIONS: FrequencyRegion[] = [
  { id: 'r2020-national', versionId: 'v2020', name: '全国分区' },
  { id: 'r2020-coastal', versionId: 'v2020', name: '沿海分区' },
  { id: 'r2024-national', versionId: 'v2024', name: '全国分区' },
  { id: 'r2024-urban', versionId: 'v2024', name: '城市分区' },
]

const FOOTNOTE_CONTENTS: Record<string, Record<string, string>> = {
  v2020: {
    '5.150A': '2.4GHz 频段共用条款。',
    '5.286': '航空移动业务保护条款。',
    CN12: '沿海地区特别说明。',
    A32: '监测业务应急说明。',
  },
  v2024: {
    '5.150A': '2.4GHz 频段共用条款。',
    '5.286': '航空移动业务保护条款。',
    '3.4A': '3.5GHz 频段 5G 相关说明。',
    A32: '监测业务应急说明。',
  },
}

const ALLOCATIONS: Record<string, AllocationSeed[]> = {
  'v2020:r2020-national': [
    {
      startHz: 88_000_000,
      endHz: 108_000_000,
      primaryServices: [{ name: '广播业务', footnoteIds: [] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 108_000_000,
      endHz: 137_000_000,
      primaryServices: [{ name: '航空移动(R)业务', footnoteIds: ['5.286'] }],
      secondaryServices: [{ name: '航空导航业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 2_400_000_000,
      endHz: 2_483_500_000,
      primaryServices: [{ name: '无线电定位业务', footnoteIds: ['5.150A'] }],
      secondaryServices: [{ name: '工业科学医疗应用', footnoteIds: [] }],
      standaloneFootnoteIds: ['CN12'],
    },
  ],
  'v2020:r2020-coastal': [
    {
      startHz: 137_000_000,
      endHz: 174_000_000,
      primaryServices: [{ name: '海上移动业务', footnoteIds: ['CN12'] }],
      secondaryServices: [{ name: '固定业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 406_000_000,
      endHz: 470_000_000,
      primaryServices: [{ name: '陆地移动业务', footnoteIds: ['A32'] }],
      secondaryServices: [{ name: '无线电测定业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
  ],
  'v2024:r2024-national': [
    {
      startHz: 470_000_000,
      endHz: 694_000_000,
      primaryServices: [{ name: '移动业务', footnoteIds: [] }],
      secondaryServices: [{ name: '广播业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 3_300_000_000,
      endHz: 3_600_000_000,
      primaryServices: [{ name: '移动业务(5G)', footnoteIds: ['3.4A'] }],
      secondaryServices: [{ name: '固定业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
  ],
  'v2024:r2024-urban': [
    {
      startHz: 108_000_000,
      endHz: 137_000_000,
      primaryServices: [{ name: '航空移动(R)业务', footnoteIds: ['5.286'] }],
      secondaryServices: [{ name: '航空导航业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 3_300_000_000,
      endHz: 3_600_000_000,
      primaryServices: [{ name: '移动业务(5G)', footnoteIds: ['3.4A'] }],
      secondaryServices: [{ name: '固定业务', footnoteIds: [] }],
      standaloneFootnoteIds: ['A32'],
    },
  ],
}

const DOCUMENTS: MockDocument[] = [
  {
    id: 'doc-001',
    title: '无线电频率划分规定（2024）',
    fileName: 'rf-allocation-2024.pdf',
    snippet: '规定 9kHz 至 3000GHz 频率范围内各类业务划分。',
    updatedAt: '2025-11-08',
    previewUrl: 'https://example.com/docs/rf-allocation-2024',
    downloadUrl: 'https://example.com/download/rf-allocation-2024.pdf',
    content: '法规全文内容。',
  },
  {
    id: 'doc-002',
    title: '无线电台管理办法',
    fileName: 'station-management.docx',
    snippet: '说明电台设置、使用与监督管理要求。',
    updatedAt: '2025-06-10',
    downloadUrl: 'https://example.com/download/station-management.docx',
    content: '管理办法全文内容。',
  },
]

const QUERY_HISTORY: QueryHistoryItem[] = [
  {
    id: 'h-001',
    type: 'frequency',
    title: '检索 108MHz - 137MHz',
    createdAt: '2026-04-20T09:20:00+08:00',
    payload: {
      versionIds: ['v2024'],
      regionIds: ['r2024-national'],
      startHz: 108_000_000,
      endHz: 137_000_000,
    },
  },
]

function buildColumnKey(versionId: string, regionId: string): string {
  return `${versionId}:${regionId}`
}

function clone<T>(value: T): T {
  if (value === undefined) {
    return value
  }
  return JSON.parse(JSON.stringify(value)) as T
}

function randomDelay(): number {
  return 160 + Math.floor(Math.random() * 220)
}

function wait<T>(value: T): Promise<T> {
  return new Promise((resolve) => {
    setTimeout(() => resolve(clone(value)), randomDelay())
  })
}

function overlaps(startA: number, endA: number, startB: number, endB: number): boolean {
  return startA < endB && startB < endA
}

function normalizeServiceNames(names: string[]): string[] {
  const seen = new Set<string>()
  const result: string[] = []

  for (const raw of names) {
    const value = raw.trim()
    if (!value || seen.has(value)) {
      continue
    }
    seen.add(value)
    result.push(value)
  }

  return result
}

function getServiceNames(lines: Array<{ name: string }>): string[] {
  return lines.map((line) => line.name.trim()).filter((name) => name.length > 0)
}

function collectFootnotesByVersion(
  columns: Array<{ versionId: string; cards: FrequencyAllocationCard[] }>,
): Record<string, Record<string, string>> {
  const result: Record<string, Record<string, string>> = {}

  for (const column of columns) {
    if (!result[column.versionId]) {
      result[column.versionId] = {}
    }

    const source = FOOTNOTE_CONTENTS[column.versionId] ?? {}
    const target = result[column.versionId]

    for (const card of column.cards) {
      for (const service of card.primaryServices) {
        for (const footnoteId of service.footnoteIds) {
          target[footnoteId] = source[footnoteId] ?? '脚注内容暂缺'
        }
      }
      for (const service of card.secondaryServices) {
        for (const footnoteId of service.footnoteIds) {
          target[footnoteId] = source[footnoteId] ?? '脚注内容暂缺'
        }
      }
      for (const footnoteId of card.standaloneFootnoteIds) {
        target[footnoteId] = source[footnoteId] ?? '脚注内容暂缺'
      }
    }
  }

  return result
}

function buildColumnsFromRegions(
  versionIds: string[],
  regionIds: string[],
  cardFilter: (seed: AllocationSeed) => boolean,
): Array<{
  columnId: string
  versionId: string
  regionId: string
  label: string
  cards: FrequencyAllocationCard[]
}> {
  const regionSet = new Set(regionIds)

  const regions = REGIONS.filter((region) => versionIds.includes(region.versionId) && regionSet.has(region.id))

  return regions
    .map((region) => {
      const version = VERSIONS.find((item) => item.id === region.versionId)
      if (!version) {
        return null
      }

      const key = buildColumnKey(region.versionId, region.id)
      const seeds = ALLOCATIONS[key] ?? []
      const cards = seeds
        .filter(cardFilter)
        .sort((a, b) => a.startHz - b.startHz || a.endHz - b.endHz)
        .map((seed, index) => ({
          ...seed,
          id: `${key}-${seed.startHz}-${seed.endHz}-${index}`,
        }))

      return {
        columnId: key,
        versionId: version.id,
        regionId: region.id,
        label: `${version.name} · ${region.name}`,
        cards,
      }
    })
    .filter((item): item is NonNullable<typeof item> => item !== null)
}

export const mockApi = {
  async login(payload: LoginRequest): Promise<LoginResponse> {
    const account = USER_ACCOUNTS.find(
      (item) => item.username === payload.username.trim() && item.password === payload.password,
    )

    if (!account) {
      throw new Error('用户名或密码错误')
    }

    return wait({
      token: `mock-token-${account.user.id}`,
      user: account.user,
    })
  },

  async getCurrentUser(token: string): Promise<UserProfile> {
    const account = USER_ACCOUNTS.find((item) => token.endsWith(item.user.id))

    if (!account) {
      throw new Error('登录状态已失效')
    }

    return wait(account.user)
  },

  async getVersions(): Promise<RegulationVersion[]> {
    return wait(VERSIONS)
  },

  async getRegions(versionIds: string[]): Promise<FrequencyRegion[]> {
    const selected = new Set(versionIds)
    return wait(REGIONS.filter((region) => selected.has(region.versionId)))
  },

  async getFrequencyServiceOptions(versionIds: string[], regionIds: string[]): Promise<FrequencyServiceOptionsResponse> {
    const columns = buildColumnsFromRegions(versionIds, regionIds, () => true)

    const primarySet = new Set<string>()
    const secondarySet = new Set<string>()

    for (const column of columns) {
      for (const card of column.cards) {
        for (const name of getServiceNames(card.primaryServices)) {
          primarySet.add(name)
        }
        for (const name of getServiceNames(card.secondaryServices)) {
          secondarySet.add(name)
        }
      }
    }

    return wait({
      primaryServiceNames: [...primarySet].sort((a, b) => a.localeCompare(b)),
      secondaryServiceNames: [...secondarySet].sort((a, b) => a.localeCompare(b)),
    })
  },

  async searchFrequency(payload: FrequencySearchRequest): Promise<FrequencySearchResponse> {
    const columns = buildColumnsFromRegions(
      payload.versionIds,
      payload.regionIds,
      (seed) => overlaps(seed.startHz, seed.endHz, payload.startHz, payload.endHz),
    )

    return wait({
      columns,
      footnotes: collectFootnotesByVersion(columns),
    })
  },

  async searchFrequencyByService(payload: FrequencyServiceSearchRequest): Promise<FrequencySearchResponse> {
    const primaryNames = normalizeServiceNames(payload.primaryServiceNames)
    const secondaryNames = normalizeServiceNames(payload.secondaryServiceNames)
    const mode: FrequencyServiceMatchMode = payload.matchMode === 'all' ? 'all' : 'any'

    const columns = buildColumnsFromRegions(payload.versionIds, payload.regionIds, (seed) => {
      const primarySet = new Set(getServiceNames(seed.primaryServices))
      const secondarySet = new Set(getServiceNames(seed.secondaryServices))

      if (mode === 'all') {
        return (
          primaryNames.every((name) => primarySet.has(name)) &&
          secondaryNames.every((name) => secondarySet.has(name))
        )
      }

      return (
        primaryNames.some((name) => primarySet.has(name)) ||
        secondaryNames.some((name) => secondarySet.has(name))
      )
    })

    return wait({
      columns,
      footnotes: collectFootnotesByVersion(columns),
    })
  },

  async getFootnote(footnoteId: string, versionId: string): Promise<{ id: string; versionId: string; content: string }> {
    const versionFootnotes = FOOTNOTE_CONTENTS[versionId] ?? {}

    return wait({
      id: footnoteId,
      versionId,
      content: versionFootnotes[footnoteId] ?? '脚注内容暂缺。',
    })
  },

  async searchDocuments(payload: DocumentSearchRequest): Promise<DocumentSearchResponse> {
    const keyword = payload.keyword.trim().toLowerCase()
    const page = payload.page ?? 1
    const pageSize = payload.pageSize ?? 20

    const matched = DOCUMENTS.filter((document) => {
      if (!keyword) {
        return true
      }

      const titleMatched = document.title.toLowerCase().includes(keyword)
      const snippetMatched = document.snippet.toLowerCase().includes(keyword)
      const contentMatched = document.content.toLowerCase().includes(keyword)

      return payload.fullText ? titleMatched || snippetMatched || contentMatched : titleMatched
    })

    const start = (page - 1) * pageSize
    const paged = matched.slice(start, start + pageSize).map(({ content, ...publicDoc }) => publicDoc)

    return wait({
      items: paged,
      total: matched.length,
      page,
      pageSize,
    })
  },

  async getDocumentAccess(documentId: string): Promise<DocumentAccessResponse> {
    const document = DOCUMENTS.find((item) => item.id === documentId)
    if (!document) {
      throw new Error('文档不存在')
    }

    return wait({
      documentId: document.id,
      fileName: document.fileName,
      canPreview: Boolean(document.previewUrl),
      previewUrl: document.previewUrl,
      downloadUrl: document.downloadUrl,
    })
  },

  async askSmart(payload: SmartQueryRequest): Promise<SmartQueryResponse> {
    const prompt = payload.prompt.trim()
    return wait({
      answer: `已收到你的问题：${prompt || '（空）'}。你可以继续限定版本、分区和业务名称来获取更精确的法规结果。`,
    })
  },

  async getQueryHistory(page = 1, pageSize = 20): Promise<SearchHistoryResponse> {
    const start = (page - 1) * pageSize
    const items = QUERY_HISTORY.slice(start, start + pageSize)

    return wait({
      items,
      total: QUERY_HISTORY.length,
      page,
      pageSize,
    })
  },

  async appendHistory(item: SearchHistoryCreateRequest | QueryHistoryItem): Promise<void> {
    let next: QueryHistoryItem

    if ('id' in item) {
      next = item
    } else if (item.type === 'frequency') {
      next = {
        id: `h-${Date.now()}`,
        type: 'frequency',
        title: item.title,
        createdAt: new Date().toISOString(),
        payload: item.payload as Extract<QueryHistoryItem, { type: 'frequency' }>['payload'],
      }
    } else if (item.type === 'document') {
      next = {
        id: `h-${Date.now()}`,
        type: 'document',
        title: item.title,
        createdAt: new Date().toISOString(),
        payload: item.payload as Extract<QueryHistoryItem, { type: 'document' }>['payload'],
      }
    } else {
      next = {
        id: `h-${Date.now()}`,
        type: 'smart',
        title: item.title,
        createdAt: new Date().toISOString(),
        payload: item.payload as Extract<QueryHistoryItem, { type: 'smart' }>['payload'],
      }
    }

    QUERY_HISTORY.unshift(next)
    if (QUERY_HISTORY.length > 30) {
      QUERY_HISTORY.pop()
    }

    return wait(undefined)
  },
}

