// Import/export helpers. The .topster codec itself lives in the Go backend;
// these functions bridge the editor's localStorage charts to native dialogs.

import type { ActionResult } from '../lib/backend'
import type { Chart, ChartItem, StoredChart, StoredCharts } from '../types'
import { backend } from '../lib/backend'
import { initialState, useStore } from '../store'
import { BackgroundTypes } from '../types'
import { forceRefresh } from './chart'
import {
  appendChart,
  findByUuid,
  getActiveChart,
  getActiveChartUuid,
  getStoredCharts,
  setActiveChart,
  updateStoredChart,
} from './localStorage'

export interface ImportSummary {
  title: string
  fileName: string
  importedCount: number
  totalInFile: number
}

const HEX_COLOR_RE = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function toPositiveInt(value: unknown, fallback: number): number {
  const n = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(n))
    return fallback
  const rounded = Math.trunc(n)
  return rounded >= 1 ? rounded : fallback
}

// Converts external/imported data into the editor's internal chart model
// while preserving unknown fields (layout, metadata, future options).
export function normalizeChart(raw: unknown): Chart {
  const src = isRecord(raw) ? raw : {}
  const defaults = initialState.chart

  const sizeSrc = isRecord(src.size) ? src.size : {}
  const x = toPositiveInt(sizeSrc.x, defaults.size.x)
  const y = toPositiveInt(sizeSrc.y, defaults.size.y)

  const itemsSrc = Array.isArray(src.items) ? src.items : []
  const itemCount = Math.max(144, itemsSrc.length)
  const items: Array<ChartItem | null> = Array.from({ length: itemCount }, (_, index) => {
    const rawItem = itemsSrc[index]
    if (!isRecord(rawItem))
      return null
    return {
      ...rawItem,
      title: typeof rawItem.title === 'string' ? rawItem.title : String(rawItem.title ?? ''),
      creator: rawItem.creator === undefined || rawItem.creator === null
        ? undefined
        : String(rawItem.creator),
      coverURL: typeof rawItem.coverURL === 'string' ? rawItem.coverURL : String(rawItem.coverURL ?? ''),
    } as ChartItem
  })

  const backgroundColor = typeof src.backgroundColor === 'string' && HEX_COLOR_RE.test(src.backgroundColor.trim())
    ? src.backgroundColor.trim()
    : defaults.backgroundColor
  const textColor = typeof src.textColor === 'string' && src.textColor.trim()
    ? src.textColor.trim()
    : defaults.textColor
  const gap = typeof src.gap === 'number' && Number.isFinite(src.gap) && src.gap >= 0
    ? src.gap
    : defaults.gap

  const chart: Chart = {
    ...defaults,
    ...src,
    title: typeof src.title === 'string' ? src.title : '',
    items,
    size: { x, y },
    backgroundUrl: typeof src.backgroundUrl === 'string' ? src.backgroundUrl : '',
    backgroundColor,
    backgroundType: src.backgroundType === BackgroundTypes.Image ? BackgroundTypes.Image : BackgroundTypes.Color,
    showNumbers: typeof src.showNumbers === 'boolean' ? src.showNumbers : defaults.showNumbers,
    showTitles: typeof src.showTitles === 'boolean' ? src.showTitles : defaults.showTitles,
    gap,
    font: typeof src.font === 'string' && src.font.trim() ? src.font : defaults.font,
    textColor,
    shadows: typeof src.shadows === 'boolean' ? src.shadows : defaults.shadows,
    roundCorners: typeof src.roundCorners === 'boolean' ? src.roundCorners : defaults.roundCorners,
  } as Chart

  return chart
}

export function normalizeStoredChart(raw: unknown): StoredChart {
  const src = isRecord(raw) ? raw : {}
  const timestamp = typeof src.timestamp === 'number' && Number.isFinite(src.timestamp)
    ? src.timestamp
    : Date.now()
  return {
    ...src,
    timestamp,
    data: normalizeChart(src.data),
  } as StoredChart
}

// Opens a native file picker and imports .topster files compatible with
// Topsters.org. Imported charts become active in the editor.
export async function importTopsterFile(): Promise<ImportSummary | null> {
  const result = await backend.importTopster()
  if (result.canceled || !result.chartsJson)
    return null

  let parsed: unknown
  try {
    parsed = JSON.parse(result.chartsJson)
  }
  catch {
    throw new Error('가져온 차트 데이터가 올바른 JSON 형식이 아닙니다.')
  }
  if (!isRecord(parsed)) {
    throw new Error('가져온 차트 데이터의 형식이 올바르지 않습니다.')
  }

  const uuids = Object.keys(parsed)
  if (uuids.length === 0) {
    throw new Error('파일에 차트가 들어 있지 않습니다.')
  }

  let firstImportedUuid: string | null = null
  let importedCount = 0

  for (const uuid of uuids) {
    const rawEntry = parsed[uuid]
    if (!isRecord(rawEntry) || !isRecord(rawEntry.data))
      continue

    const stored = normalizeStoredChart(rawEntry)
    const title = stored.data.title?.trim() || 'Untitled'
    const existing = findByUuid(uuid)

    if (existing) {
      const overwrite = window.confirm(`"${title}" 차트가 이미 저장되어 있습니다. 덮어쓸까요?`)
      if (!overwrite)
        continue
      updateStoredChart(stored, uuid)
    }
    else {
      appendChart(stored, uuid)
    }

    if (!firstImportedUuid)
      firstImportedUuid = uuid
    importedCount++
  }

  if (!firstImportedUuid) {
    throw new Error('가져올 수 있는 차트가 없습니다.')
  }

  setActiveChart(firstImportedUuid)
  forceRefresh()

  const newlyActive = getStoredCharts()[firstImportedUuid]
  return {
    title: newlyActive?.data.title?.trim() || 'Untitled',
    fileName: result.fileName || '',
    importedCount,
    totalInFile: uuids.length,
  }
}

// Exports the currently edited chart to a .topster file that Topsters.org
// can import. All chart fields (including unknown ones) are preserved.
export async function exportCurrentChart(): Promise<ActionResult> {
  const store = useStore()
  const uuid = getActiveChartUuid()
  if (!uuid) {
    throw new Error('내보낼 차트를 찾을 수 없습니다.')
  }
  const active = getActiveChart()

  // JSON clone unwraps Vue's reactive proxies and keeps every field.
  const chartData = JSON.parse(JSON.stringify(store.chart)) as Chart
  const exportObject: StoredCharts = {
    [uuid]: {
      ...(active || {}),
      timestamp: active?.timestamp ?? Date.now(),
      data: chartData,
    },
  }
  const timestamp = exportObject[uuid].timestamp
  const title = chartData.title?.trim()
  const suggested = title || `Untitled ${timestamp}`

  return backend.exportTopster(JSON.stringify(exportObject), suggested)
}
