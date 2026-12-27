<script setup lang="ts">
import type { SearchResult } from '../../../types'
import { ref, watch } from 'vue'
import { searchItems } from '../../../helpers/search'
import { formatError } from '../../../lib/backend'
import { SearchTypes } from '../../../types'
import CustomItemForm from './CustomItemForm.vue'
import LoadingEllipses from './LoadingEllipses.vue'

interface Props {
  searchType: SearchTypes
}

const props = defineProps<Props>()

const emit = defineEmits([
  'updateResults',
])

const loading = ref(false)
const errorMessage = ref('')
const searchbox = ref<HTMLInputElement | null>(null)

function emitUpdateResults(results: SearchResult[]) {
  emit('updateResults', results)
}

async function handleSearch() {
  if (loading.value)
    return

  const query = searchbox.value?.value ?? ''
  if (!query.trim())
    return

  errorMessage.value = ''
  loading.value = true
  try {
    const results = await searchItems(query, props.searchType)
    emit('updateResults', results)
  }
  catch (error) {
    errorMessage.value = formatError(error)
    emit('updateResults', [])
  }
  finally {
    loading.value = false
  }
}

function getInputPlaceholder() {
  if (props.searchType === SearchTypes.Custom)
    return 'Enter URL'
  return `Search for ${props.searchType}`
}

watch(() => props.searchType, () => {
  errorMessage.value = ''
})
</script>

<template>
  <CustomItemForm
    v-if="searchType === SearchTypes.Custom"
    @update-results="emitUpdateResults"
  />
  <template v-else>
    <form
      class="add-form"
      @submit.prevent="handleSearch"
    >
      <div class="form-flex">
        <input
          id="search-input"
          ref="searchbox"
          :placeholder="getInputPlaceholder()"
        >
        <button type="submit" class="submit-button" :disabled="loading">
          <LoadingEllipses v-if="loading" />
          <span v-else>🔎</span>
        </button>
      </div>
    </form>
    <p v-if="errorMessage" class="search-error">
      {{ errorMessage }}
    </p>
  </template>
</template>

<style scoped>
.form-flex {
  display: flex;
  gap: 6px;
  margin: 0 10px;
}

#search-input {
  height: 36px;
  flex-grow: 1;
  font-size: 1rem;
  min-width: 0;
}

#search-input::placeholder {
  color: rgba(0, 0, 0, 0.5);
}

.submit-button {
  border-radius: 6px;
  border: none;
  height: 36px;
  width: 36px;
  flex-shrink: 0;
  background-color: var(--input-bg);
  cursor: pointer;
}

.submit-button:disabled {
  cursor: default;
}

.search-error {
  margin: 8px 10px 0;
  padding: 7px 9px;
  border-radius: 5px;
  font-size: 0.78rem;
  line-height: 1.4;
  background: rgba(120, 35, 35, 0.4);
  border: 1px solid rgba(240, 100, 100, 0.5);
  color: #ffd1d1;
}
</style>
