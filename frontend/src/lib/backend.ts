// Typed wrapper around the Wails Go bindings (window.go.main.App.*).
// Keeping the bridge in one place makes it easy to mock in tests and gives
// the rest of the frontend proper TypeScript types.

import type { SearchResult } from '../types'

export interface WallpaperTemplate {
  id: string
  name: string
  canvasWidth: number
  canvasHeight: number
  background: string
  imageX: number
  imageY: number
  imageHeight: number
  anchor?: string
  description?: string
  builtin: boolean
}

export interface WallpaperRenderResult {
  templateId: string
  canvasWidth: number
  canvasHeight: number
  sourceWidth: number
  sourceHeight: number
  imageX: number
  imageY: number
  imageWidth: number
  imageHeight: number
  filePath: string
  previewDataUrl: string
  renderedAt: number
}

export interface ActionResult {
  canceled: boolean
  filePath?: string
  message?: string
}

export interface ImportResult {
  canceled: boolean
  filePath?: string
  fileName?: string
  chartsJson?: string
  chartCount: number
}

export interface AppInfo {
  name: string
  version: string
  platform: string
  dataDir: string
  license: string
}

interface NativeBridge {
  GetAppInfo(): Promise<AppInfo>
  GetTemplates(): Promise<WallpaperTemplate[]>
  RenderWallpaper(chartImage: string, templateId: string): Promise<WallpaperRenderResult>
  ApplyLatestWallpaper(): Promise<ActionResult>
  SaveWallpaperAs(suggestedName: string): Promise<ActionResult>
  SaveCurrentWindowsWallpaper(suggestedName: string): Promise<ActionResult>
  SaveChartImageAs(chartImage: string, suggestedName: string): Promise<ActionResult>
  ImportTopster(): Promise<ImportResult>
  ExportTopster(chartsJson: string, suggestedName: string): Promise<ActionResult>
  DecodeTopster(text: string): Promise<string>
  EncodeTopster(chartsJson: string): Promise<string>
  Search(query: string, kind: string): Promise<SearchResult[]>
  FetchImageDataURL(url: string): Promise<string>
}

declare global {
  interface Window {
    go?: {
      main?: {
        App?: NativeBridge
      }
    }
  }
}

export function isDesktopRuntime(): boolean {
  return Boolean(window.go?.main?.App)
}

function bridge(): NativeBridge {
  const app = window.go?.main?.App
  if (!app) {
    throw new Error('Wails 백엔드에 연결할 수 없습니다. 데스크톱 앱으로 실행해 주세요.')
  }
  return app
}

export function formatError(error: unknown): string {
  if (error instanceof Error)
    return error.message
  if (typeof error === 'string')
    return error
  if (error && typeof error === 'object' && 'message' in error)
    return String((error as { message: unknown }).message)
  return String(error)
}

export const backend = {
  getAppInfo: (): Promise<AppInfo> => bridge().GetAppInfo(),
  getTemplates: (): Promise<WallpaperTemplate[]> => bridge().GetTemplates(),
  renderWallpaper: (chartImage: string, templateId: string): Promise<WallpaperRenderResult> =>
    bridge().RenderWallpaper(chartImage, templateId),
  applyLatestWallpaper: (): Promise<ActionResult> => bridge().ApplyLatestWallpaper(),
  saveWallpaperAs: (suggestedName: string): Promise<ActionResult> => bridge().SaveWallpaperAs(suggestedName),
  saveCurrentWindowsWallpaper: (suggestedName: string): Promise<ActionResult> =>
    bridge().SaveCurrentWindowsWallpaper(suggestedName),
  saveChartImageAs: (chartImage: string, suggestedName: string): Promise<ActionResult> =>
    bridge().SaveChartImageAs(chartImage, suggestedName),
  importTopster: (): Promise<ImportResult> => bridge().ImportTopster(),
  exportTopster: (chartsJson: string, suggestedName: string): Promise<ActionResult> =>
    bridge().ExportTopster(chartsJson, suggestedName),
  decodeTopster: (text: string): Promise<string> => bridge().DecodeTopster(text),
  encodeTopster: (chartsJson: string): Promise<string> => bridge().EncodeTopster(chartsJson),
  search: (query: string, kind: string): Promise<SearchResult[]> => bridge().Search(query, kind),
  fetchImageDataURL: (url: string): Promise<string> => bridge().FetchImageDataURL(url),
}
