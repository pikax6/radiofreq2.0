import type {
  DocumentSearchRequest,
  DocumentSearchResult,
  FrequencyAllocationCard,
  FrequencyRegion,
  FrequencySearchRequest,
  FrequencySearchResponse,
  LoginRequest,
  LoginResponse,
  QueryHistoryItem,
  RegulationVersion,
  SmartQueryRequest,
  SmartQueryResponse,
  UserProfile,
} from '@/types/domain'

interface UserAccount {
  username: string
  password: string
  user: UserProfile
}

interface MockDocument extends DocumentSearchResult {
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
      displayName: '监管员 李明',
      role: '监管机构用户',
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
    },
  },
]

const VERSIONS: RegulationVersion[] = [
  {
    id: 'v2020',
    name: '无线电频率划分规定（2020）',
    effectiveDate: '2020-01-01',
  },
  {
    id: 'v2024',
    name: '无线电频率划分规定（2024）',
    effectiveDate: '2024-07-01',
  },
]

const REGIONS: FrequencyRegion[] = [
  { id: 'r2020-national', versionId: 'v2020', name: '全国分区' },
  { id: 'r2020-coastal', versionId: 'v2020', name: '沿海重点分区' },
  { id: 'r2024-national', versionId: 'v2024', name: '全国分区' },
  { id: 'r2024-urban', versionId: 'v2024', name: '城市群分区' },
]

const FOOTNOTE_CONTENTS: Record<string, Record<string, string>> = {
  v2020: {
    '5.150A': '在 2 400-2 483.5 MHz 频段内，工业、科学和医疗应用按规定共享使用。',
    '5.286': '本频段内航空移动业务应优先保障航空安全相关通信。',
    CN12: '我国注：沿海地区在特定时段可引入海上移动辅助业务。',
    '7.3B': '脚注 7.3B：次要业务不得对主要业务造成有害干扰。',
    A32: 'A32：监测业务在国家应急状态下可获得临时保护。',
  },
  v2024: {
    '5.150A': '在 2 400-2 483.5 MHz 频段内，工业、科学和医疗应用按规定共享使用。',
    '5.286': '本频段内航空移动业务应优先保障航空安全相关通信。',
    CN12: '我国注：沿海地区在特定时段可引入海上移动辅助业务。',
    '7.3B': '脚注 7.3B：次要业务不得对主要业务造成有害干扰。',
    '3.4A': '3 300-3 600 MHz 在重点城市可用于 5G 增强移动宽带试验。',
    A32: 'A32：监测业务在国家应急状态下可获得临时保护。',
  },
}

const ALLOCATIONS: Record<string, AllocationSeed[]> = {
  'v2020:r2020-national': [
    {
      startHz: 88_000_000,
      endHz: 108_000_000,
      primaryServices: [{ name: '广播业务', footnoteIds: [] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: ['7.3B'] }],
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
      startHz: 406_000_000,
      endHz: 470_000_000,
      primaryServices: [{ name: '陆地移动业务', footnoteIds: ['A32'] }],
      secondaryServices: [{ name: '固定业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 2_400_000_000,
      endHz: 2_483_500_000,
      primaryServices: [{ name: '无线电定位业务', footnoteIds: [] }],
      secondaryServices: [{ name: '工业科学医疗应用', footnoteIds: ['5.150A'] }],
      standaloneFootnoteIds: ['CN12'],
    },
    {
      startHz: 3_300_000_000,
      endHz: 3_600_000_000,
      primaryServices: [{ name: '固定业务', footnoteIds: [] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
  ],
  'v2020:r2020-coastal': [
    {
      startHz: 88_000_000,
      endHz: 108_000_000,
      primaryServices: [{ name: '广播业务', footnoteIds: [] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 137_000_000,
      endHz: 174_000_000,
      primaryServices: [{ name: '海上移动业务', footnoteIds: ['CN12'] }],
      secondaryServices: [{ name: '固定业务', footnoteIds: ['7.3B'] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 406_000_000,
      endHz: 470_000_000,
      primaryServices: [{ name: '陆地移动业务', footnoteIds: [] }],
      secondaryServices: [{ name: '无线电测定业务', footnoteIds: [] }],
      standaloneFootnoteIds: ['A32'],
    },
    {
      startHz: 2_400_000_000,
      endHz: 2_483_500_000,
      primaryServices: [{ name: '无线电定位业务', footnoteIds: [] }],
      secondaryServices: [{ name: '工业科学医疗应用', footnoteIds: ['5.150A'] }],
      standaloneFootnoteIds: [],
    },
  ],
  'v2024:r2024-national': [
    {
      startHz: 88_000_000,
      endHz: 108_000_000,
      primaryServices: [{ name: '广播业务', footnoteIds: [] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: ['7.3B'] }],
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
      startHz: 470_000_000,
      endHz: 694_000_000,
      primaryServices: [{ name: '移动业务', footnoteIds: [] }],
      secondaryServices: [{ name: '广播业务', footnoteIds: [] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 2_400_000_000,
      endHz: 2_483_500_000,
      primaryServices: [{ name: '无线电定位业务', footnoteIds: ['5.150A'] }],
      secondaryServices: [{ name: '移动业务', footnoteIds: [] }],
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
      startHz: 470_000_000,
      endHz: 694_000_000,
      primaryServices: [{ name: '移动业务', footnoteIds: [] }],
      secondaryServices: [{ name: '广播业务', footnoteIds: ['7.3B'] }],
      standaloneFootnoteIds: [],
    },
    {
      startHz: 2_400_000_000,
      endHz: 2_483_500_000,
      primaryServices: [{ name: '无线电定位业务', footnoteIds: [] }],
      secondaryServices: [{ name: '工业科学医疗应用', footnoteIds: ['5.150A'] }],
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
    snippet: '规定了 9 kHz 至 3000 GHz 频率范围内各无线电业务的划分。',
    updatedAt: '2025-11-08',
    previewUrl: 'https://example.com/docs/rf-allocation-2024',
    downloadUrl: 'https://example.com/download/rf-allocation-2024.pdf',
    content: '无线电频率划分规定 2024 全文，包含脚注、附录与管理条款。',
  },
  {
    id: 'doc-002',
    title: '无线电台管理办法',
    fileName: 'station-management.docx',
    snippet: '明确无线电台设置、使用与监督检查管理要求。',
    updatedAt: '2025-06-10',
    downloadUrl: 'https://example.com/download/station-management.docx',
    content: '无线电台管理办法正文，涉及审批流程、备案和处罚条款。',
  },
  {
    id: 'doc-003',
    title: '沿海地区无线电监测技术导则',
    fileName: 'coast-monitoring-guide.pdf',
    snippet: '重点说明沿海频段监测方法和干扰排查流程。',
    updatedAt: '2024-12-01',
    previewUrl: 'https://example.com/docs/coast-monitoring-guide',
    downloadUrl: 'https://example.com/download/coast-monitoring-guide.pdf',
    content: '技术导则覆盖监测站部署、测向校准和跨区域协同处置。',
  },
]

const QUERY_HISTORY: QueryHistoryItem[] = [
  {
    id: 'h-001',
    type: 'frequency',
    title: '检索 108 MHz - 137 MHz（2024 全国分区）',
    createdAt: '2026-04-20T09:20:00+08:00',
    payload: {
      versionIds: ['v2024'],
      regionIds: ['r2024-national'],
      startHz: 108_000_000,
      endHz: 137_000_000,
    },
  },
  {
    id: 'h-002',
    type: 'document',
    title: '检索文档：无线电台管理办法',
    createdAt: '2026-04-20T09:12:00+08:00',
    payload: {
      keyword: '无线电台 管理',
      fullText: false,
    },
  },
  {
    id: 'h-003',
    type: 'smart',
    title: '智能检索：2.4GHz 频段常见用途',
    createdAt: '2026-04-20T09:07:00+08:00',
    payload: {
      prompt: '2.4GHz 频段在法规中主要有哪些业务用途？',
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
  return 180 + Math.floor(Math.random() * 260)
}

function wait<T>(value: T): Promise<T> {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      try {
        resolve(clone(value))
      } catch (error) {
        reject(error)
      }
    }, randomDelay())
  })
}

function overlaps(startA: number, endA: number, startB: number, endB: number): boolean {
  return startA < endB && startB < endA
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

export const mockApi = {
  async login(payload: LoginRequest): Promise<LoginResponse> {
    const account = USER_ACCOUNTS.find(
      (item) => item.username === payload.username.trim() && item.password === payload.password,
    )

    if (!account) {
      throw new Error('用户名或密码错误，请联系管理员获取有效账号。')
    }

    return wait({
      token: `mock-token-${account.user.id}`,
      user: account.user,
    })
  },

  async getCurrentUser(token: string): Promise<UserProfile> {
    const account = USER_ACCOUNTS.find((item) => token.endsWith(item.user.id))

    if (!account) {
      throw new Error('登录状态已失效。')
    }

    return wait(account.user)
  },

  async getVersions(): Promise<RegulationVersion[]> {
    return wait(VERSIONS)
  },

  async getRegions(versionIds: string[]): Promise<FrequencyRegion[]> {
    const selected = new Set(versionIds)
    const data = REGIONS.filter((region) => selected.has(region.versionId))
    return wait(data)
  },

  async searchFrequency(payload: FrequencySearchRequest): Promise<FrequencySearchResponse> {
    const regionSet = new Set(payload.regionIds)

    const regions = REGIONS.filter(
      (region) => payload.versionIds.includes(region.versionId) && regionSet.has(region.id),
    )

    const columns = regions
      .map((region) => {
        const version = VERSIONS.find((item) => item.id === region.versionId)
        if (!version) {
          return null
        }

        const key = buildColumnKey(region.versionId, region.id)
        const seeds = ALLOCATIONS[key] ?? []

        const cards = seeds
          .filter((seed) => overlaps(seed.startHz, seed.endHz, payload.startHz, payload.endHz))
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

  async searchDocuments(payload: DocumentSearchRequest): Promise<DocumentSearchResult[]> {
    const keyword = payload.keyword.trim().toLowerCase()

    const data = DOCUMENTS.filter((document) => {
      if (!keyword) {
        return true
      }

      const titleMatched = document.title.toLowerCase().includes(keyword)
      const snippetMatched = document.snippet.toLowerCase().includes(keyword)
      const contentMatched = document.content.toLowerCase().includes(keyword)

      if (payload.fullText) {
        return titleMatched || snippetMatched || contentMatched
      }

      return titleMatched
    }).map(({ content, ...publicDoc }) => publicDoc)

    return wait(data)
  },

  async askSmart(payload: SmartQueryRequest): Promise<SmartQueryResponse> {
    const prompt = payload.prompt.trim()

    let answer =
      '已收到你的检索请求。我可以继续按“法规条款 + 频率范围 + 业务类别”三维度做结构化解析。'

    if (/2\.4|2400|2483/.test(prompt)) {
      answer =
        '2.4 GHz 段通常对应无线电定位和 ISM/移动相关业务。建议在频率检索页选择目标法规版本后，输入 2400-2483.5 MHz 做精确比对。'
    } else if (/航空|108|137/.test(prompt)) {
      answer =
        '108-137 MHz 常见于航空移动(R)和航空导航业务，建议同步查看相关脚注以确认保护条件和干扰约束。'
    } else if (/脚注|footnote/i.test(prompt)) {
      answer =
        '脚注常用于描述共享条件、保护限制和地区附加条款。点击频率结果中的脚注编号可查看详细内容。'
    }

    return wait({ answer })
  },

  async getQueryHistory(): Promise<QueryHistoryItem[]> {
    return wait(QUERY_HISTORY)
  },

  async appendHistory(item: QueryHistoryItem): Promise<void> {
    QUERY_HISTORY.unshift(item)

    if (QUERY_HISTORY.length > 30) {
      QUERY_HISTORY.pop()
    }

    return wait(undefined)
  },
}

