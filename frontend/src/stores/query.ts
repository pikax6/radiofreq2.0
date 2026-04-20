import { defineStore } from 'pinia'
import { api } from '@/services/api'
import type {
  DocumentHistoryPayload,
  FrequencyHistoryPayload,
  QueryHistoryItem,
  SmartHistoryPayload,
} from '@/types/domain'

interface QueryState {
  history: QueryHistoryItem[]
  historyLoaded: boolean
  pendingFrequencyPayload: FrequencyHistoryPayload | null
  pendingDocumentPayload: DocumentHistoryPayload | null
  pendingSmartPrompt: string
}

type NewHistoryItem =
  | {
      type: 'frequency'
      title: string
      payload: FrequencyHistoryPayload
    }
  | {
      type: 'document'
      title: string
      payload: DocumentHistoryPayload
    }
  | {
      type: 'smart'
      title: string
      payload: SmartHistoryPayload
    }

function makeHistoryId(): string {
  return `h-${Date.now()}-${Math.floor(Math.random() * 1000)}`
}

function currentTimeIso(): string {
  return new Date().toISOString()
}

export const useQueryStore = defineStore('query', {
  state: (): QueryState => ({
    history: [],
    historyLoaded: false,
    pendingFrequencyPayload: null,
    pendingDocumentPayload: null,
    pendingSmartPrompt: '',
  }),

  actions: {
    async fetchHistory(force = false) {
      if (!force && this.historyLoaded) {
        return
      }

      const response = await api.getQueryHistory(1, 10)
      this.history = response.items
      this.historyLoaded = true
    },

    preloadFrequency(payload: FrequencyHistoryPayload) {
      this.pendingFrequencyPayload = payload
    },

    consumeFrequencyPayload(): FrequencyHistoryPayload | null {
      const payload = this.pendingFrequencyPayload
      this.pendingFrequencyPayload = null
      return payload
    },

    preloadDocument(payload: DocumentHistoryPayload) {
      this.pendingDocumentPayload = payload
    },

    consumeDocumentPayload(): DocumentHistoryPayload | null {
      const payload = this.pendingDocumentPayload
      this.pendingDocumentPayload = null
      return payload
    },

    preloadSmartPrompt(payload: SmartHistoryPayload) {
      this.pendingSmartPrompt = payload.prompt
    },

    consumeSmartPrompt(): string {
      const prompt = this.pendingSmartPrompt
      this.pendingSmartPrompt = ''
      return prompt
    },

    async appendHistory(item: NewHistoryItem) {
      const base = {
        id: makeHistoryId(),
        title: item.title,
        createdAt: currentTimeIso(),
      }

      let completeItem: QueryHistoryItem

      if (item.type === 'frequency') {
        completeItem = {
          ...base,
          type: 'frequency',
          payload: item.payload,
        }
      } else if (item.type === 'document') {
        completeItem = {
          ...base,
          type: 'document',
          payload: item.payload,
        }
      } else {
        completeItem = {
          ...base,
          type: 'smart',
          payload: item.payload,
        }
      }

      this.history.unshift(completeItem)
      if (this.history.length > 10) {
        this.history.pop()
      }

      await api.appendHistory({
        type: item.type,
        title: item.title,
        payload: item.payload,
      })
    },
  },
})
