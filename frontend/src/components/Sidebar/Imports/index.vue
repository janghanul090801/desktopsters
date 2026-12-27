<script setup lang="ts">
import type { Ref } from 'vue'
import {
  BIcon2CircleFill,
  BIconArrowDownSquare,
  BIconArrowUpSquare,
} from 'bootstrap-icons-vue'
import { ref } from 'vue'
import { exportCurrentChart, importTopsterFile } from '../../../helpers/imports'
import { importTopsters2 } from '../../../helpers/topsters2'
import { formatError } from '../../../lib/backend'

const topsters2ImportRef: Ref<HTMLInputElement | null> = ref(null)

const busy = ref<'' | 'export' | 'import' | 'topsters2'>('')
const statusMessage = ref('')
const errorMessage = ref('')

function clearMessages() {
  statusMessage.value = ''
  errorMessage.value = ''
}

async function handleExport() {
  if (busy.value)
    return
  clearMessages()
  busy.value = 'export'
  try {
    const result = await exportCurrentChart()
    if (!result.canceled) {
      statusMessage.value = result.filePath
        ? `.topster 파일로 저장했습니다: ${result.filePath}`
        : '.topster 파일로 저장했습니다.'
    }
  }
  catch (error) {
    errorMessage.value = formatError(error)
  }
  finally {
    busy.value = ''
  }
}

async function handleImport() {
  if (busy.value)
    return
  clearMessages()
  busy.value = 'import'
  try {
    const summary = await importTopsterFile()
    if (summary) {
      const extra = summary.importedCount > 1
        ? ` (${summary.importedCount}개 차트 가져옴)`
        : ''
      statusMessage.value = `"${summary.title}" 차트를 가져왔습니다.${extra}`
    }
  }
  catch (error) {
    errorMessage.value = formatError(error)
  }
  finally {
    busy.value = ''
  }
}

function importTopsters2ChartsPicked(event: Event) {
  event.preventDefault()
  topsters2ImportRef.value?.click()
}

async function onTopsters2FileSelected(event: Event) {
  if (busy.value)
    return
  clearMessages()
  busy.value = 'topsters2'
  try {
    await importTopsters2(event)
    statusMessage.value = 'Topsters 2 파일 처리가 끝났습니다.'
  }
  catch (error) {
    errorMessage.value = formatError(error)
  }
  finally {
    busy.value = ''
  }
}
</script>

<template>
  <div class="container">
    <p class="description">
      Topsters.org와 호환되는 <code>.topster</code> 파일을 불러오거나 저장할 수 있습니다.
    </p>
    <div id="import-export">
      <button :disabled="Boolean(busy)" @click="handleExport">
        <BIconArrowDownSquare />
        <span>{{ busy === 'export' ? 'Saving...' : 'Export .topster' }}</span>
      </button>
      <button :disabled="Boolean(busy)" @click="handleImport">
        <BIconArrowUpSquare />
        <span>{{ busy === 'import' ? 'Importing...' : 'Import .topster' }}</span>
      </button>
      <button class="import-button wide" :disabled="Boolean(busy)" @click="importTopsters2ChartsPicked">
        <BIcon2CircleFill />
        <span>{{ busy === 'topsters2' ? 'Importing...' : 'Import from Topsters 2' }}</span>
      </button>
    </div>

    <div v-if="statusMessage" class="message success">
      {{ statusMessage }}
    </div>
    <div v-if="errorMessage" class="message error">
      {{ errorMessage }}
    </div>

    <input
      ref="topsters2ImportRef"
      type="file"
      style="display: none"
      accept="application/json,.json,.topster"
      @change="onTopsters2FileSelected"
    >
  </div>
</template>

<style scoped>
.container {
  width: 100%;
  display: flex;
  gap: 12px;
  flex-flow: column;
}

.description {
  margin: 0;
  font-size: 0.8rem;
  line-height: 1.45;
  color: #c8c8c8;
}

.description code {
  color: #ffb59a;
}

#import-export {
  width: 100%;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

#import-export button {
  min-height: 80px;
  background: #393939;
  border: none;
  font-size: 0.8rem;
  border-radius: 6px;
  display: flex;
  justify-content: center;
  align-items: center;
  flex-flow: column;
  gap: 6px;
  color: white;
  cursor: pointer;
}

#import-export button.wide {
  grid-column: 1 / -1;
  min-height: 64px;
}

#import-export button:hover:not(:disabled) {
  color: var(--accent);
  text-decoration: underline;
}

#import-export button:disabled {
  opacity: 0.55;
  cursor: default;
}

#import-export button svg {
  width: 26px;
  height: 26px;
}

.message {
  padding: 9px 10px;
  border-radius: 6px;
  font-size: 0.78rem;
  line-height: 1.4;
  word-break: break-all;
}

.message.success {
  background: rgba(35, 100, 60, 0.35);
  border: 1px solid rgba(90, 200, 130, 0.45);
  color: #c9f2d7;
}

.message.error {
  background: rgba(120, 35, 35, 0.4);
  border: 1px solid rgba(240, 100, 100, 0.5);
  color: #ffd1d1;
}
</style>
