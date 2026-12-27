/* eslint-disable no-alert */

// Import of Topsters 2 backup files. This logic is carried over from the
// original Topsters.org source so existing Topsters 2 backups can still be
// loaded; it runs entirely in the webview.

import type { ChartItem, StoredChart } from '../types'
import { BackgroundTypes } from '../types'
import { forceRefresh } from './chart'
import { normalizeChart } from './imports'
import { appendChart, getNewestChartUuid, setActiveChart } from './localStorage'

function toArrayBuffer(data: Uint8Array): ArrayBuffer {
  return data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength) as ArrayBuffer
}

async function unzlib(data: Uint8Array) {
  const stream = new Response(toArrayBuffer(data)).body.pipeThrough(new DecompressionStream('deflate'))
  return new Uint8Array(await new Response(stream).arrayBuffer())
}

export async function importTopsters2(event: Event) {
  const input = event.target as HTMLInputElement | null
  const files = input?.files
  if (!files || files.length === 0)
    return

  try {
    const rawText = await files[0].text()
    // Topsters 2 exports have their charcodes shifted up by 17 and are
    // base64 encoded.
    const unshifted = atob(rawText
      .split('')
      .map(char => String.fromCharCode(char.charCodeAt(0) - 17))
      .join(''))

    const charts = JSON.parse(unshifted)[0]
    const options = JSON.parse(charts.options)

    const newCharts: StoredChart[] = []
    const failed: string[] = []

    for (const chart of Object.entries(options.charts)) {
      let prefix = `${chart[0]}-`
      if (prefix === 'cards-')
        prefix = ''
      const name = chart[1] as string

      try {
        const custom = JSON.parse(charts[`${prefix}custom`])
        const size = charts[`${prefix}size`]
        const chartSize = { x: 3, y: 3 }
        switch (size) {
          case '25': // Collage
            chartSize.x = custom.columns
            chartSize.y = custom.rows
            break
          case '40': // Top 40
            chartSize.x = 5
            chartSize.y = 8
            break
          case '42': // Top 42
            chartSize.x = 6
            chartSize.y = 7
            break
          case '100': // Top 100
            chartSize.x = 10
            chartSize.y = 10
            break
          default:
            chartSize.x = 12
            chartSize.y = 12
            break
        }

        let background = charts[`${prefix}background`]
        if (!background.startsWith('#')) {
          try {
            const imgURL = background.match(/url\("(.+?)"\)/)
            if (imgURL === null)
              throw new Error('image URL is empty')
            background = imgURL[1]
          }
          catch {
            background = '#000000'
          }
        }

        const textDecoder = new TextDecoder()
        const chartCards = charts[`${prefix}cards`] as string
        const cardsCompressed = Uint8Array.from(
          atob(chartCards.substring(1, chartCards.length - 1)),
          c => c.charCodeAt(0),
        )
        const unzlibbed = await unzlib(cardsCompressed)
        const cards = JSON.parse(textDecoder.decode(unzlibbed)) as Array<{ src: string, title: string }>

        const items: Array<ChartItem | null> = []
        for (const card of cards) {
          if (card.src === '') {
            items.push(null)
            continue
          }
          items.push({
            title: card.title,
            coverURL: card.src,
          })
        }

        const isColor = background.startsWith('#')
        const newChart: StoredChart = {
          timestamp: new Date().getTime(),
          data: normalizeChart({
            title: '',
            items,
            size: chartSize,
            backgroundColor: isColor ? background : '#000000',
            backgroundType: isColor ? BackgroundTypes.Color : BackgroundTypes.Image,
            backgroundUrl: isColor ? '' : background,
            shadows: custom.shadowed,
            showNumbers: charts[`${prefix}numbered`] === 'true',
            showTitles: charts[`${prefix}titled`] === 'true',
            gap: custom.padding * 5,
            font: custom.fontFamily,
            roundCorners: false,
          }),
        }
        newCharts.push(newChart)
      }
      catch (error) {
        console.error(error)
        failed.push(name)
      }
    }

    if (failed.length > 0)
      alert(`다음 차트를 가져오지 못했습니다: ${failed.join(', ')}`)

    newCharts.forEach(stored => appendChart(stored))
    if (newCharts.length > 0) {
      setActiveChart(getNewestChartUuid())
      forceRefresh()
      alert('Topsters 2 차트를 가져왔습니다.')
    }
    else {
      alert('가져올 수 있는 Topsters 2 차트가 없습니다.')
    }
  }
  catch (error) {
    console.error(error)
    alert(`선택한 파일은 올바른 Topsters 2 백업이 아닙니다: ${error}`)
  }
  finally {
    if (input)
      input.value = ''
  }
}
