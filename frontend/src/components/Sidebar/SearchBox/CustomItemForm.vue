<script setup lang="ts">
import type { Ref } from 'vue'
import type { SearchResult } from '../../../types'
import { ref } from 'vue'

const emit = defineEmits([
  'updateResults',
])

const urlInput: Ref<HTMLInputElement | null> = ref(null)
const titleInput: Ref<HTMLInputElement | null> = ref(null)
const creatorInput: Ref<HTMLInputElement | null> = ref(null)
const errorMessage = ref('')

function buildResultItem() {
  const imageURL = urlInput.value?.value.trim() || ''
  if (!imageURL) {
    errorMessage.value = '이미지 링크를 입력해 주세요.'
    return
  }
  errorMessage.value = ''

  const title = titleInput.value?.value.trim() || 'Custom item'
  const creator = creatorInput.value?.value.trim() || undefined

  const item: SearchResult = {
    id: `custom-${Date.now()}`,
    title,
    creator,
    coverUrl: imageURL,
    source: 'Custom',
  }

  emit('updateResults', [item])
}
</script>

<template>
  <div id="custom-form">
    <div class="custom-form-item">
      <label for="custom-image-url">
        Image Link
      </label>
      <input
        id="custom-image-url"
        ref="urlInput"
        required
        type="text"
      >
    </div>
    <div class="custom-form-item">
      <label for="custom-image-title">
        Title
      </label>
      <input
        id="custom-image-title"
        ref="titleInput"
        type="text"
      >
    </div>
    <div class="custom-form-item">
      <label for="custom-image-creator">
        Creator (Optional)
      </label>
      <input
        id="custom-image-creator"
        ref="creatorInput"
        type="text"
      >
    </div>
    <p v-if="errorMessage" class="form-error">
      {{ errorMessage }}
    </p>
    <button
      type="button"
      @click="buildResultItem"
    >
      Generate chart item
    </button>
  </div>
</template>

<style scoped>
#custom-form {
  display: flex;
  flex-flow: column;
  gap: 10px;
  margin: 0 10px;
}

#custom-form button {
  margin: auto;
  font-size: 1rem;
  cursor: pointer;
}

.custom-form-item label {
  display: block;
  font-size: 0.8rem;
}

.custom-form-item input {
  width: 100%;
}

.form-error {
  margin: 0;
  font-size: 0.78rem;
  color: #ffb0b0;
}
</style>
