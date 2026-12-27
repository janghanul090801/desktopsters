<script setup lang="ts">
import type { SearchResult } from '../../../types'
import { useStore } from '../../../store'
import ResultItem from './ResultItem.vue'

interface Props {
  results: SearchResult[]
  resultsType: string
}

const props = defineProps<Props>()

const store = useStore()

function toChartItem(result: SearchResult) {
  return {
    title: result.title,
    creator: result.creator || undefined,
    coverURL: result.coverUrl,
  }
}

function addToChart(item: SearchResult): void {
  // Get the index of the first null chart slot
  const firstEmptyIndex = store.chart.items.indexOf(null)
  const totalSlots = store.chart.size.x * store.chart.size.y

  // Only add an item if there's a visible slot
  if (firstEmptyIndex !== -1 && firstEmptyIndex < totalSlots) {
    store.addItem({ item: toChartItem(item), index: firstEmptyIndex })
  }
}

function initDrag(event: DragEvent, result: SearchResult): void {
  const dragData = JSON.stringify({
    item: toChartItem(result),
  })

  if (event.dataTransfer) {
    event.dataTransfer.setData('application/json', dragData)
    event.dataTransfer.effectAllowed = 'copy'
  }
}
</script>

<template>
  <div id="results-div">
    <ul>
      <li
        v-for="result in props.results"
        :key="result.id"
        :title="result.creator ? `${result.creator} - ${result.title}` : result.title"
      >
        <ResultItem
          :image-data="{ src: result.coverUrl, alt: result.title }"
          draggable="true"
          @click="addToChart(result)"
          @dragstart="(event) => initDrag(event, result)"
        />
      </li>
    </ul>
    <p class="hint">
      클릭하면 첫 번째 빈 칸에 추가되고, 차트로 드래그하면 원하는 칸에 배치할 수 있습니다.
    </p>
  </div>
</template>

<style scoped>
#results-div {
  margin: 0 10px;
}

ul {
  display: grid;
  grid-template-columns: repeat(auto-fill, 90px);
  align-items: center;
  justify-content: space-evenly;
  gap: 4px;
  padding: 0;
  max-height: 300px;
  overflow-y: auto;
}

li {
  list-style-type: none;
}

li img {
  width: 100%;
  aspect-ratio: 1 / 1;
  object-fit: cover;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 2px;
}

li img:hover {
  cursor: pointer;
  outline: 2px solid var(--accent);
}

.hint {
  margin: 8px 0 0;
  font-size: 0.72rem;
  line-height: 1.4;
  color: #a8a8a8;
  text-align: center;
}
</style>
