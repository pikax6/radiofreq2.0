import { defineStore } from 'pinia'
import { api } from '@/services/api'
import type { LoginRequest, UserProfile } from '@/types/domain'

interface AuthState {
  token: string | null
  user: UserProfile | null
  hydrated: boolean
}

const AUTH_STORAGE_KEY = 'radiofreq.auth'

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    token: null,
    user: null,
    hydrated: false,
  }),

  getters: {
    isAuthenticated: (state) => Boolean(state.token && state.user),
    can: (state) => (permission: string) => Boolean(state.user?.permissions?.includes(permission)),
  },

  actions: {
    hydrate() {
      if (this.hydrated) {
        return
      }

      if (typeof window === 'undefined') {
        this.hydrated = true
        return
      }

      const raw = window.localStorage.getItem(AUTH_STORAGE_KEY)
      if (!raw) {
        this.hydrated = true
        return
      }

      try {
        const parsed = JSON.parse(raw) as Pick<AuthState, 'token' | 'user'>
        this.token = parsed.token ?? null
        this.user = parsed.user ?? null
      } catch {
        window.localStorage.removeItem(AUTH_STORAGE_KEY)
      }

      this.hydrated = true
    },

    async login(payload: LoginRequest) {
      const response = await api.login(payload)
      this.token = response.token
      this.user = response.user
      this.persist()
    },

    async refreshCurrentUser() {
      if (!this.token) {
        return
      }

      try {
        this.user = await api.getCurrentUser(this.token)
        this.persist()
      } catch {
        this.logout()
      }
    },

    async updateProfile(displayName: string) {
      this.user = await api.updateCurrentUserProfile({ displayName })
      this.persist()
    },

    async updatePassword(currentPassword: string, newPassword: string) {
      await api.updateCurrentUserPassword({ currentPassword, newPassword })
    },

    logout() {
      this.token = null
      this.user = null

      if (typeof window !== 'undefined') {
        window.localStorage.removeItem(AUTH_STORAGE_KEY)
      }
    },

    persist() {
      if (typeof window === 'undefined') {
        return
      }

      window.localStorage.setItem(
        AUTH_STORAGE_KEY,
        JSON.stringify({
          token: this.token,
          user: this.user,
        }),
      )
    },
  },
})


