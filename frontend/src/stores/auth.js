import { defineStore } from 'pinia'
import { api } from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    member: null,
    links: [],
    videos: [],
    totpSetup: null,
    loading: false,
    error: null,
  }),

  getters: {
    isLoggedIn: (state) => state.member !== null,
    publicUrl: (state) =>
      state.member ? `${window.location.origin}/u/${state.member.username}` : '',
  },

  actions: {
    async fetchMe() {
      this.loading = true
      this.error = null
      try {
        const data = await api.me()
        this.member = data.member
        this.links = data.links || []
        this.videos = data.videos || []
        this.totpSetup = data.totp_setup || null
        return true
      } catch (err) {
        this.member = null
        this.links = []
        this.videos = []
        this.error = err.message
        return false
      } finally {
        this.loading = false
      }
    },

    async register(username, password, displayName, proof = '') {
      this.error = null
      try {
        await api.register({ username, password, display_name: displayName, altcha: proof })
        return await this.fetchMe()
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async login(username, password) {
      this.error = null
      try {
        const data = await api.login({ username, password })
        if (data.need_totp) {
          return { needTotp: true }
        }
        await this.fetchMe()
        return { needTotp: false }
      } catch (err) {
        this.error = err.message
        return { needTotp: false, failed: true }
      }
    },

    async logout() {
      try {
        await api.logout()
      } finally {
        this.member = null
        this.links = []
        this.videos = []
        this.totpSetup = null
      }
    },

    async saveProfile(fields) {
      this.error = null
      try {
        await api.saveProfile(fields)
        await this.fetchMe()
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async addLink(fields) {
      this.error = null
      try {
        await api.addLink(fields)
        await this.fetchMe()
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async deleteLink(linkId) {
      this.error = null
      try {
        await api.deleteLink(linkId)
        this.links = this.links.filter((l) => l.id !== linkId)
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async toggleLink(linkId) {
      this.error = null
      try {
        await api.toggleLink(linkId)
        const link = this.links.find((l) => l.id === linkId)
        if (link) {
          link.active = link.active === 1 ? 0 : 1
        }
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async addVideo(fields) {
      this.error = null
      try {
        await api.addVideo(fields)
        await this.fetchMe()
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },

    async deleteVideo(videoId) {
      this.error = null
      try {
        await api.deleteVideo(videoId)
        this.videos = this.videos.filter((v) => v.id !== videoId)
        return true
      } catch (err) {
        this.error = err.message
        return false
      }
    },
  },
})
