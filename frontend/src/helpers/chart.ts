// Functions for initializing charts and turning the current chart DOM into
// image data. Rendering reuses the editor's own #chart markup via html2canvas
// (the same renderer Topsters.org uses for "Download"), so there is no
// duplicated album layout logic.

import type { ActionResult } from '../lib/backend'
import type { Chart } from '../types'
import { backend, formatError } from '../lib/backend'
import { initialState, useStore } from '../store'
import { BackgroundTypes } from '../types'
import { appendChart, getActiveChart, setActiveChart } from './localStorage'

// 1x1 transparent PNG used when a remote image could not be downloaded.
const TRANSPARENT_PIXEL = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='
const IMAGE_PREFETCH_CONCURRENCY = 6

export function initializeFirstRun(): void {
  const newUuid = appendChart({
    timestamp: new Date().getTime(),
    data: initialState.chart,
  })

  setActiveChart(newUuid)
}

export function createNewChart() {
  const newUuid = appendChart({
    timestamp: new Date().getTime(),
    data: initialState.chart,
  })

  setActiveChart(newUuid)
}

// Forces the chart to re-render from localStorage.
export function forceRefresh() {
  const store = useStore()
  const activeChart = getActiveChart()
  if (activeChart) {
    store.setEntireChart(activeChart.data)
  }
}

function collectImageURLs(chart: Chart): string[] {
  const urls = new Set<string>()
  for (const item of chart.items) {
    const url = item?.coverURL?.trim()
    if (url)
      urls.add(url)
  }
  if (chart.backgroundType === BackgroundTypes.Image) {
    const bg = chart.backgroundUrl?.trim()
    if (bg)
      urls.add(bg)
  }
  return [...urls]
}

async function prefetchImages(chart: Chart): Promise<Map<string, string>> {
  const map = new Map<string, string>()
  const queue = collectImageURLs(chart)
  const workerCount = Math.min(IMAGE_PREFETCH_CONCURRENCY, queue.length)
  const workers = Array.from({ length: workerCount }, async () => {
    while (queue.length > 0) {
      const url = queue.shift()
      if (!url)
        continue
      if (url.startsWith('data:')) {
        map.set(url, url)
        continue
      }
      try {
        map.set(url, await backend.fetchImageDataURL(url))
      }
      catch (error) {
        console.warn('이미지를 미리 불러오지 못했습니다:', url, formatError(error))
        map.set(url, TRANSPARENT_PIXEL)
      }
    }
  })
  await Promise.all(workers)
  return map
}

// Renders the chart currently shown in the editor to a PNG data URL.
export async function renderChartToDataURL(): Promise<string> {
  const store = useStore()
  const element = document.querySelector('#chart') as HTMLElement | null
  if (!element) {
    throw new Error('차트를 찾을 수 없습니다. 잠시 후 다시 시도해 주세요.')
  }

  const chart = store.chart
  const imageMap = await prefetchImages(chart)

  try {
    await document.fonts?.ready
  }
  catch {
    // Font loading API is optional; html2canvas can render with fallbacks.
  }

  const html2CanvasModule = await import('html2canvas')
  const html2Canvas = (html2CanvasModule as unknown as { default?: unknown }).default ?? html2CanvasModule

  const canvas = await (html2Canvas as (el: HTMLElement, options: Record<string, unknown>) => Promise<HTMLCanvasElement>)(element, {
    useCORS: true,
    backgroundColor: null,
    scale: 1,
    logging: false,
    onclone: (doc: Document) => {
      const clonedChart = doc.querySelector('#chart') as HTMLElement | null
      if (!clonedChart)
        return

      // Remove the preview scale transform; otherwise the exported image is
      // captured at the editor's scaled-down size.
      clonedChart.style.transform = 'none'
      clonedChart.style.maxHeight = '10000px'
      clonedChart.style.maxWidth = '10000px'

      const placeholders = doc.querySelectorAll('.placeholder')
      for (let i = 0; i < placeholders.length; i++) {
        const ph = placeholders[i] as HTMLElement
        ph.classList.remove('placeholder')
        ph.style.boxShadow = 'none'
      }

      const images = clonedChart.querySelectorAll('img')
      images.forEach((img) => {
        const src = img.getAttribute('src') || ''
        if (!src || src.startsWith('data:'))
          return
        img.setAttribute('src', imageMap.get(src) || TRANSPARENT_PIXEL)
      })

      if (chart.backgroundType === BackgroundTypes.Image) {
        const bgUrl = (chart.backgroundUrl || '').trim()
        const replacement = bgUrl ? imageMap.get(bgUrl) : undefined
        if (replacement && replacement !== TRANSPARENT_PIXEL) {
          clonedChart.style.backgroundImage = `url("${replacement}")`
        }
        else {
          clonedChart.style.backgroundImage = 'none'
          clonedChart.style.backgroundColor = '#000000'
        }
      }
    },
  })

  return canvas.toDataURL('image/png')
}

// Renders the chart and asks the backend to save it as a plain PNG.
export async function saveChartImageAs(): Promise<ActionResult> {
  const store = useStore()
  const dataUrl = await renderChartToDataURL()
  const title = store.chart.title?.trim()
  return backend.saveChartImageAs(dataUrl, title ? `${title}.png` : 'chart.png')
}
