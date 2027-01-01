import { defineStore } from 'pinia'
import type { WallpaperRenderResult, WallpaperTemplate } from './lib/backend'
import { renderChartToDataURL } from './helpers/chart'
import { backend, formatError } from './lib/backend'
import { useStore } from './store'

const TEMPLATE_STORAGE_KEY = 'wallpaperTemplate'
const DEFAULT_TEMPLATE_ID = '1920x1080'

export type WallpaperBusy = null | 'templates' | 'preview' | 'apply' | 'save' | 'backup'

interface WallpaperState {
  templates: WallpaperTemplate[]
  selectedTemplateId: string
  platform: string
  preview: WallpaperRenderResult | null
  previewStale: boolean
  modalOpen: boolean
  busy: WallpaperBusy
  statusMessage: string
  errorMessage: string
}

async function renderCurrentWallpaper(templateId: string): Promise<WallpaperRenderResult> {
  const dataUrl = await renderChartToDataURL()
  return backend.renderWallpaper(dataUrl, templateId)
}

function buildSuggestedName(title: string, prefix: string): string {
  const trimmed = title.trim().replace(/[<>:"/\\|?*]/g, '_')
  if (trimmed)
    return `${prefix} - ${trimmed}`
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const stamp = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}`
  return `${prefix} - ${stamp}`
}

export const useWallpaperStore = defineStore('wallpaper', {
  state(): WallpaperState {
    return {
      templates: [],
      selectedTemplateId: DEFAULT_TEMPLATE_ID,
      platform: '',
      preview: null,
      previewStale: false,
      modalOpen: false,
      busy: null,
      statusMessage: '',
      errorMessage: '',
    }
  },
  getters: {
    selectedTemplate(state): WallpaperTemplate | undefined {
      return state.templates.find(t => t.id === state.selectedTemplateId)
    },
    isBusy(state): boolean {
      return state.busy !== null
    },
    hasPreview(state): boolean {
      return state.preview !== null
    },
    platformLabel(state): string {
      if (state.platform === 'darwin')
        return 'macOS'
      if (state.platform === 'windows')
        return 'Windows'
      return state.platform || '데스크톱'
    },
  },
  actions: {
    async loadTemplates() {
      if (this.templates.length > 0)
        return
      this.busy = 'templates'
      try {
        const [templates, info] = await Promise.all([
          backend.getTemplates(),
          backend.getAppInfo().catch(() => null),
        ])
        if (info)
          this.platform = info.platform
        this.templates = templates
        const saved = localStorage.getItem(TEMPLATE_STORAGE_KEY)
        if (saved && templates.some(t => t.id === saved)) {
          this.selectedTemplateId = saved
        }
        else if (templates.some(t => t.id === DEFAULT_TEMPLATE_ID)) {
          this.selectedTemplateId = DEFAULT_TEMPLATE_ID
        }
        else if (templates.length > 0) {
          this.selectedTemplateId = templates[0].id
        }
      }
      catch (error) {
        this.errorMessage = formatError(error)
      }
      finally {
        if (this.busy === 'templates')
          this.busy = null
      }
    },

    selectTemplate(id: string) {
      if (this.selectedTemplateId === id)
        return
      this.selectedTemplateId = id
      localStorage.setItem(TEMPLATE_STORAGE_KEY, id)
      this.statusMessage = ''
      this.errorMessage = ''
      if (this.preview)
        this.previewStale = true
    },

    markStale() {
      if (this.preview)
        this.previewStale = true
    },

    async generatePreview(openModal = true): Promise<WallpaperRenderResult | null> {
      if (this.busy)
        return null
      this.busy = 'preview'
      this.errorMessage = ''
      this.statusMessage = ''
      try {
        const result = await renderCurrentWallpaper(this.selectedTemplateId)
        this.preview = result
        this.previewStale = false
        if (openModal)
          this.modalOpen = true
        this.statusMessage = `미리보기를 생성했습니다. (${result.canvasWidth} × ${result.canvasHeight})`
        return result
      }
      catch (error) {
        this.errorMessage = formatError(error)
        return null
      }
      finally {
        this.busy = null
      }
    },

    async applyWallpaper() {
      if (this.busy)
        return
      this.busy = 'apply'
      this.errorMessage = ''
      this.statusMessage = ''
      try {
        const result = await renderCurrentWallpaper(this.selectedTemplateId)
        this.preview = result
        this.previewStale = false
        this.modalOpen = true
        const applied = await backend.applyLatestWallpaper()
        const platform = this.platformLabel
        this.statusMessage = `${applied.message || `${platform} 배경화면으로 적용했습니다.`} (${result.canvasWidth} × ${result.canvasHeight})`
      }
      catch (error) {
        this.errorMessage = formatError(error)
      }
      finally {
        this.busy = null
      }
    },

    async saveWallpaperAs() {
      if (this.busy)
        return
      this.busy = 'save'
      this.errorMessage = ''
      this.statusMessage = ''
      try {
        if (!this.preview || this.previewStale) {
          const result = await renderCurrentWallpaper(this.selectedTemplateId)
          this.preview = result
          this.previewStale = false
        }
        const chartStore = useStore()
        const suggested = buildSuggestedName(chartStore.chart.title || '', 'Topster Wallpaper')
        const saved = await backend.saveWallpaperAs(suggested)
        if (!saved.canceled) {
          this.statusMessage = saved.filePath
            ? `이미지를 저장했습니다: ${saved.filePath}`
            : '배경화면 이미지를 저장했습니다.'
        }
      }
      catch (error) {
        this.errorMessage = formatError(error)
      }
      finally {
        this.busy = null
      }
    },

    async saveCurrentWindowsWallpaper() {
      if (this.busy)
        return
      this.busy = 'backup'
      this.errorMessage = ''
      this.statusMessage = ''
      try {
        const platform = this.platformLabel
        const suggested = this.platform === 'darwin' ? 'current-macos-wallpaper' : 'current-windows-wallpaper'
        const saved = await backend.saveCurrentWindowsWallpaper(suggested)
        if (!saved.canceled) {
          this.statusMessage = saved.filePath
            ? `현재 ${platform} 배경화면을 저장했습니다: ${saved.filePath}`
            : `현재 ${platform} 배경화면을 저장했습니다.`
        }
      }
      catch (error) {
        this.errorMessage = formatError(error)
      }
      finally {
        this.busy = null
      }
    },

    openPreview() {
      if (this.preview)
        this.modalOpen = true
    },

    closeModal() {
      this.modalOpen = false
    },

    clearMessages() {
      this.statusMessage = ''
      this.errorMessage = ''
    },
  },
})
