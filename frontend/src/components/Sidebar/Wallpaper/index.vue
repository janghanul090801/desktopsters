<script setup lang="ts">
import { computed } from 'vue'
import { useWallpaperStore } from '../../../wallpaperStore'

const wallpaper = useWallpaperStore()
const selected = computed(() => wallpaper.selectedTemplate)

function onTemplateChange(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  wallpaper.selectTemplate(value)
}
</script>

<template>
  <div class="wallpaper-panel">
    <div class="panel-heading">
      <h3>Wallpaper Template</h3>
      <p class="hint">
        현재 차트를 선택한 템플릿의 해상도와 배치에 맞춰 검은색 배경 위에 합성합니다.
      </p>
    </div>

    <div v-if="wallpaper.templates.length === 0" class="empty-state">
      템플릿을 불러오는 중...
    </div>

    <template v-else>
      <div class="field">
        <label for="wallpaper-template">Template</label>
        <select
          id="wallpaper-template"
          :value="wallpaper.selectedTemplateId"
          :disabled="wallpaper.isBusy"
          @change="onTemplateChange"
        >
          <option v-for="t in wallpaper.templates" :key="t.id" :value="t.id">
            {{ t.name }}
          </option>
        </select>
      </div>

      <div v-if="selected" class="template-card">
        <div class="detail-row">
          <span>Canvas</span>
          <strong>{{ selected.canvasWidth }} × {{ selected.canvasHeight }} px</strong>
        </div>
        <div class="detail-row">
          <span>Background</span>
          <span class="bg-value">
            <i class="bg-swatch" :style="{ backgroundColor: selected.background || '#000000' }" />
            {{ selected.background || '#000000' }}
          </span>
        </div>
        <div class="detail-row">
          <span>Image X / Y</span>
          <strong v-if="selected.anchor === 'top-right'">우상단 고정 (X 자동 · Y 0)</strong>
          <strong v-else>X {{ selected.imageX }} · Y {{ selected.imageY }}</strong>
        </div>
        <div class="detail-row">
          <span>Image Height</span>
          <strong>{{ selected.imageHeight }} px</strong>
        </div>
        <div v-if="selected.anchor === 'top-right'" class="detail-row">
          <span>Anchor</span>
          <strong>Top-Right (우상단에 붙이기)</strong>
        </div>
        <div class="detail-row">
          <span>Image Width</span>
          <strong>Auto (원본 비율 유지)</strong>
        </div>
        <div v-if="selected.description" class="detail-row">
          <span>Aspect</span>
          <strong>{{ selected.description }}</strong>
        </div>
      </div>

      <p class="hint small">
        Topster 이미지의 너비는 원본 비율을 유지하면서 지정된 높이에 맞춰 자동 계산됩니다.
      </p>

      <div class="button-stack">
        <button
          class="action-button primary"
          :disabled="wallpaper.isBusy"
          @click="wallpaper.generatePreview()"
        >
          {{ wallpaper.busy === 'preview' ? '미리보기 생성 중...' : '미리보기 생성' }}
        </button>
        <button
          class="action-button"
          :disabled="wallpaper.isBusy"
          @click="wallpaper.applyWallpaper()"
        >
          {{ wallpaper.busy === 'apply' ? '배경화면 적용 중...' : `${wallpaper.platformLabel} 배경화면으로 적용` }}
        </button>
        <div class="button-row">
          <button
            class="action-button"
            :disabled="wallpaper.isBusy"
            @click="wallpaper.saveWallpaperAs()"
          >
            {{ wallpaper.busy === 'save' ? '저장 중...' : '이미지 저장' }}
          </button>
          <button
            class="action-button"
            :disabled="!wallpaper.hasPreview || wallpaper.isBusy"
            @click="wallpaper.openPreview()"
          >
            미리보기 열기
          </button>
        </div>
      </div>

      <button
        v-if="wallpaper.preview"
        class="preview-card"
        type="button"
        @click="wallpaper.openPreview()"
      >
        <img :src="wallpaper.preview.previewDataUrl" alt="Wallpaper preview">
        <span class="preview-meta">
          <span>{{ wallpaper.preview.canvasWidth }} × {{ wallpaper.preview.canvasHeight }}</span>
          <span v-if="wallpaper.previewStale" class="stale-badge">변경됨</span>
          <span v-else class="fresh-badge">최신</span>
        </span>
      </button>

      <div v-if="wallpaper.statusMessage" class="message success">
        {{ wallpaper.statusMessage }}
      </div>
      <div v-if="wallpaper.errorMessage" class="message error">
        {{ wallpaper.errorMessage }}
      </div>

      <div class="separator" />

      <button
        class="action-button subtle"
        :disabled="wallpaper.isBusy"
        @click="wallpaper.saveCurrentWindowsWallpaper()"
      >
        {{ wallpaper.busy === 'backup' ? '저장 중...' : `현재 ${wallpaper.platformLabel} 배경화면 저장` }}
      </button>
    </template>
  </div>
</template>

<style scoped>
.wallpaper-panel {
  display: flex;
  flex-flow: column;
  gap: 12px;
}

.panel-heading h3 {
  margin: 0 0 6px;
  font-size: 1.05rem;
}

.hint {
  margin: 0;
  font-size: 0.82rem;
  line-height: 1.45;
  color: #c8c8c8;
}

.hint.small {
  font-size: 0.76rem;
  color: #a8a8a8;
}

.empty-state {
  padding: 20px 0;
  text-align: center;
  color: #b0b0b0;
}

.field {
  display: flex;
  flex-flow: column;
  gap: 6px;
}

.field label {
  font-size: 0.82rem;
  color: #d8d8d8;
}

.field select {
  width: 100%;
  height: 34px;
  font-size: 0.9rem;
}

.template-card {
  display: flex;
  flex-flow: column;
  gap: 7px;
  padding: 12px;
  background: rgba(45, 45, 45, 0.85);
  border: 1px solid rgba(90, 90, 90, 0.5);
  border-radius: 6px;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  font-size: 0.82rem;
  color: #d0d0d0;
}

.detail-row strong {
  color: #ffffff;
  font-weight: 600;
  text-align: right;
}

.bg-value {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #ffffff;
  font-weight: 600;
}

.bg-swatch {
  display: inline-block;
  width: 16px;
  height: 16px;
  border-radius: 3px;
  border: 1px solid #888;
}

.button-stack {
  display: flex;
  flex-flow: column;
  gap: 8px;
}

.button-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.action-button {
  min-height: 38px;
  padding: 8px 10px;
  border: none;
  border-radius: 6px;
  background: #393939;
  color: #ffffff;
  font-size: 0.88rem;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease, opacity 0.15s ease;
}

.action-button:hover:not(:disabled) {
  background: #4a4a4a;
  color: var(--accent);
}

.action-button.primary {
  background: var(--accent);
  color: #161616;
  font-weight: 700;
}

.action-button.primary:hover:not(:disabled) {
  background: #ff9673;
  color: #161616;
}

.action-button.subtle {
  background: rgba(57, 57, 57, 0.55);
  font-size: 0.82rem;
}

.action-button:disabled {
  opacity: 0.5;
  cursor: default;
}

.preview-card {
  display: block;
  width: 100%;
  padding: 0;
  border: 1px solid rgba(120, 120, 120, 0.5);
  border-radius: 6px;
  overflow: hidden;
  background: #000000;
  cursor: pointer;
  text-align: left;
}

.preview-card img {
  display: block;
  width: 100%;
  max-height: 190px;
  object-fit: cover;
}

.preview-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 9px;
  font-size: 0.76rem;
  color: #e0e0e0;
  background: #1b1b1b;
}

.stale-badge {
  color: #ffcb6b;
}

.fresh-badge {
  color: #8fe3a8;
}

.message {
  padding: 9px 10px;
  border-radius: 6px;
  font-size: 0.8rem;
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

.separator {
  border-top: 1px solid rgba(60, 60, 60, 0.9);
  margin: 2px 0;
}
</style>
