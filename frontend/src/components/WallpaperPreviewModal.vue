<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useWallpaperStore } from '../wallpaperStore'

const wallpaper = useWallpaperStore()
const preview = computed(() => wallpaper.preview)
const templateName = computed(() => wallpaper.selectedTemplate?.name
  || (preview.value ? `${preview.value.canvasWidth} × ${preview.value.canvasHeight}` : ''))

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && wallpaper.modalOpen && !wallpaper.isBusy)
    wallpaper.closeModal()
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

function onBackdropClick() {
  if (!wallpaper.isBusy)
    wallpaper.closeModal()
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="wallpaper.modalOpen && preview"
      class="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-label="Wallpaper preview"
      @click.self="onBackdropClick"
    >
      <div class="modal-card">
        <header class="modal-header">
          <div>
            <h2>Wallpaper Preview</h2>
            <p class="subtitle">
              {{ templateName }} · {{ preview.canvasWidth }} × {{ preview.canvasHeight }}
            </p>
          </div>
          <button class="close-button" :disabled="wallpaper.isBusy" title="닫기" @click="wallpaper.closeModal()">
            ✕
          </button>
        </header>

        <div class="modal-body">
          <div class="preview-frame">
            <img :src="preview.previewDataUrl" alt="Generated wallpaper preview">
          </div>

          <div class="meta-grid">
            <div class="meta-item">
              <span>Canvas</span>
              <strong>{{ preview.canvasWidth }} × {{ preview.canvasHeight }}</strong>
            </div>
            <div class="meta-item">
              <span>Chart Image</span>
              <strong>{{ preview.sourceWidth }} × {{ preview.sourceHeight }} px</strong>
            </div>
            <div class="meta-item">
              <span>Placed Size</span>
              <strong>{{ preview.imageWidth }} × {{ preview.imageHeight }} px</strong>
            </div>
            <div class="meta-item">
              <span>Position</span>
              <strong>X {{ preview.imageX }} · Y {{ preview.imageY }}</strong>
            </div>
          </div>

          <div v-if="wallpaper.previewStale" class="banner warning">
            차트나 템플릿이 변경되었습니다. 최신 상태로 배경화면을 만들려면 <strong>다시 생성</strong>을 눌러 주세요.
          </div>
          <div v-if="wallpaper.statusMessage" class="banner success">
            {{ wallpaper.statusMessage }}
          </div>
          <div v-if="wallpaper.errorMessage" class="banner error">
            {{ wallpaper.errorMessage }}
          </div>
        </div>

        <footer class="modal-footer">
          <button class="modal-button" :disabled="wallpaper.isBusy" @click="wallpaper.generatePreview(true)">
            {{ wallpaper.busy === 'preview' ? '생성 중...' : '다시 생성' }}
          </button>
          <button class="modal-button primary" :disabled="wallpaper.isBusy" @click="wallpaper.applyWallpaper()">
            {{ wallpaper.busy === 'apply' ? '적용 중...' : `${wallpaper.platformLabel} 배경화면으로 적용` }}
          </button>
          <button class="modal-button" :disabled="wallpaper.isBusy" @click="wallpaper.saveWallpaperAs()">
            {{ wallpaper.busy === 'save' ? '저장 중...' : '이미지 저장' }}
          </button>
          <button class="modal-button" :disabled="wallpaper.isBusy" @click="wallpaper.closeModal()">
            닫기
          </button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(0, 0, 0, 0.78);
  backdrop-filter: blur(4px);
}

.modal-card {
  width: min(1180px, calc(100vw - 48px));
  max-height: calc(100vh - 48px);
  max-height: calc(100dvh - 48px);
  display: flex;
  flex-flow: column;
  background: #181818;
  border: 1px solid rgba(120, 120, 120, 0.4);
  border-radius: 10px;
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.7);
  overflow: hidden;
  color: #ffffff;
  font-family: "Nunito", "Malgun Gothic", sans-serif;
}

.modal-header {
  flex: 0 0 auto;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  padding: 16px 20px 12px;
  border-bottom: 1px solid rgba(80, 80, 80, 0.5);
}

.modal-header h2 {
  margin: 0;
  font-size: 1.2rem;
  color: var(--accent);
}

.subtitle {
  margin: 3px 0 0;
  font-size: 0.84rem;
  color: #c0c0c0;
}

.close-button {
  flex: 0 0 auto;
  width: 34px;
  height: 34px;
  border: none;
  border-radius: 6px;
  background: #2f2f2f;
  color: #ffffff;
  font-size: 1rem;
  cursor: pointer;
}

.close-button:hover:not(:disabled) {
  background: #454545;
}

.modal-body {
  flex: 1 1 auto;
  min-height: 0;
  padding: 16px 20px;
  overflow-y: auto;
  display: flex;
  flex-flow: column;
  gap: 12px;
}

.preview-frame {
  display: flex;
  align-items: center;
  justify-content: center;
  background: #0b0b0b;
  border: 1px solid rgba(90, 90, 90, 0.5);
  border-radius: 6px;
  padding: 8px;
  min-height: 200px;
}

.preview-frame img {
  display: block;
  max-width: 100%;
  max-height: 58vh;
  object-fit: contain;
  box-shadow: 0 4px 18px rgba(0, 0, 0, 0.6);
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 8px;
}

.meta-item {
  display: flex;
  flex-flow: column;
  gap: 2px;
  padding: 8px 10px;
  border-radius: 6px;
  background: rgba(45, 45, 45, 0.65);
}

.meta-item span {
  font-size: 0.72rem;
  color: #b0b0b0;
}

.meta-item strong {
  font-size: 0.86rem;
  font-weight: 600;
}

.banner {
  padding: 9px 12px;
  border-radius: 6px;
  font-size: 0.84rem;
  line-height: 1.45;
}

.banner.warning {
  background: rgba(120, 88, 20, 0.35);
  border: 1px solid rgba(255, 200, 100, 0.45);
  color: #ffe2aa;
}

.banner.success {
  background: rgba(35, 100, 60, 0.35);
  border: 1px solid rgba(90, 200, 130, 0.45);
  color: #c9f2d7;
}

.banner.error {
  background: rgba(120, 35, 35, 0.4);
  border: 1px solid rgba(240, 100, 100, 0.5);
  color: #ffd1d1;
}

.modal-footer {
  flex: 0 0 auto;
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 20px 16px;
  border-top: 1px solid rgba(80, 80, 80, 0.5);
}

.modal-button {
  min-height: 38px;
  padding: 8px 14px;
  border: none;
  border-radius: 6px;
  background: #343434;
  color: #ffffff;
  font-size: 0.88rem;
  cursor: pointer;
}

.modal-button:hover:not(:disabled) {
  background: #484848;
  color: var(--accent);
}

.modal-button.primary {
  background: var(--accent);
  color: #161616;
  font-weight: 700;
}

.modal-button.primary:hover:not(:disabled) {
  background: #ff9673;
  color: #161616;
}

.modal-button:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
