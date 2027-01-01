<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { AppInfo } from '../../lib/backend'
import { backend, formatError } from '../../lib/backend'

const info = ref<AppInfo | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    info.value = await backend.getAppInfo()
  }
  catch (e) {
    error.value = formatError(e)
  }
})
</script>

<template>
  <div class="info-panel">
    <h2>Topster Wallpaper</h2>
    <p>
      Topsters.org의 에디터와 <code>.topster</code> 차트 형식을 기반으로 만든 Windows / macOS 데스크톱 배경화면 제작 앱입니다.
    </p>

    <h3>주요 기능</h3>
    <ul>
      <li>기존 <code>.topster</code> 차트 가져오기 / 내보내기</li>
      <li>앨범 검색, 추가, 삭제, 교체, 드래그로 순서 변경</li>
      <li>해상도별 Wallpaper Template에 맞춘 배경화면 합성</li>
      <li>미리보기 및 Windows / macOS 배경화면 적용 / 이미지 저장</li>
    </ul>

    <h3>라이선스</h3>
    <p>
      이 앱은 Topsters.org 원본 소스(AGPL-3.0)를 기반으로 수정되었으며, AGPL-3.0 라이선스에 따라 배포됩니다.
      전체 소스 코드와 수정 내역은 배포본에 포함된 README.md, NOTICE 문서 및 소스 저장소에서 확인할 수 있습니다.
    </p>

    <div v-if="info" class="app-meta">
      <div><span>Version</span><strong>{{ info.version }}</strong></div>
      <div><span>Platform</span><strong>{{ info.platform }}</strong></div>
      <div><span>License</span><strong>{{ info.license }}</strong></div>
      <div><span>Data folder</span><strong class="path">{{ info.dataDir }}</strong></div>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<style scoped>
.info-panel {
  font-size: 0.86rem;
  line-height: 1.5;
  color: #e0e0e0;
}

.info-panel h2 {
  margin: 0 0 8px;
  font-size: 1.15rem;
}

.info-panel h3 {
  margin: 16px 0 6px;
  font-size: 0.95rem;
}

.info-panel p {
  margin: 0 0 8px;
}

.info-panel ul {
  margin: 0;
  padding-left: 18px;
}

.info-panel li {
  margin-bottom: 4px;
}

.info-panel code {
  color: #ffb59a;
  font-size: 0.82em;
}

.app-meta {
  display: flex;
  flex-flow: column;
  gap: 4px;
  margin-top: 14px;
  padding: 10px;
  border-radius: 6px;
  background: rgba(45, 45, 45, 0.7);
  font-size: 0.78rem;
}

.app-meta div {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}

.app-meta span {
  color: #a8a8a8;
  flex-shrink: 0;
}

.app-meta strong {
  text-align: right;
  word-break: break-all;
  font-weight: 600;
}

.error {
  margin-top: 8px;
  color: #ffb0b0;
}
</style>
