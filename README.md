# Topster Wallpaper

Topsters.org 에디터와 `.topster` 차트 형식을 기반으로 만든 Windows / macOS 데스크톱 배경화면 제작 앱입니다.
기존 차트를 가져와 편집한 뒤, 모니터 해상도별 Wallpaper Template에 맞춰 합성하고 Windows 또는 macOS 바탕 화면으로 바로 적용할 수 있습니다.

- 기반 소스: [Topsters.org](https://topsters.org) (AGPL-3.0)
- 기술 구성: Wails v2 (Go 백엔드 + Vue 3 / TypeScript 프론트엔드)
- 라이선스: AGPL-3.0 (`LICENSE` 참고)

---

## 주요 기능

### Topster Editor

- Topsters.org 에디터의 차트 편집 UI와 동작을 Wails 데스크톱 앱으로 통합
- 앨범/책/게임/영화/TV 프로그램/커스텀 아이템 검색 및 추가
- 아이템 삭제, 드래그로 교체, 빈 칸으로 이동(순서 변경)
- 차트 제목, 배경(색/이미지), 칸 간격, 모서리 둥글게, 제목/번호 표시 등 옵션
- 여러 차트를 로컬에 저장하고 상단 드롭다운으로 전환

### `.topster` Import / Export

- Topsters.org에서 만든 `.topster` 파일 가져오기
- 현재 차트 목록을 `.topster` 파일로 내보내기
- 원본 Topsters 2 형식 가져오기(클라이언트 측 변환) 유지
- Last.fm 가져오기와 원본 사이트의 외부 API 연동 모듈은 제거하고, 검색은 Go 백엔드로 이전

`.topster` 파일 형식:

- UTF-8 JSON `{ "<uuid>": { "timestamp": <ms>, "data": <Chart> } }`을 zlib으로 압축한 뒤 바이트 값들을 쉼표로 구분한 10진수 ASCII 문자열로 만들고 Base64로 인코딩한 텍스트 파일
- 디코더는 위 형식 외에 일반 Base64 zlib, 평문 JSON, 구버전 배열 형식도 지원
- 구버전 필드(`background`, `roundCorners` 등) 마이그레이션 및 알 수 없는 추가 필드 보존
- Go 인코더는 `encoding/json`을 사용하므로 JSON 객체 키 순서는 원본 JS 결과와 다를 수 있지만, 디코딩 결과는 Topsters.org와 호환됩니다

### Wallpaper Template

각 템플릿은 다음 필드를 가집니다.

| 필드 | JSON 키 | 설명 |
|---|---|---|
| Canvas Width | `canvasWidth` | 최종 배경화면 너비(px) |
| Canvas Height | `canvasHeight` | 최종 배경화면 높이(px) |
| Background | `background` | 배경색(기본 `#000000`) |
| Image X | `imageX` | 차트 이미지의 왼쪽 위 X 좌표 |
| Image Y | `imageY` | 차트 이미지의 왼쪽 위 Y 좌표 |
| Image Height | `imageHeight` | 차트 이미지의 목표 높이 |
| Anchor (선택) | `anchor` | `top-left`(기본, `imageX`/`imageY` 사용) 또는 `top-right`(우상단 고정) |

차트 이미지의 너비는 렌더링된 차트 이미지의 원본 가로세로 비율을 유지한 채 `imageHeight`에 맞춰 자동 계산됩니다.
`anchor`가 `top-right`이면 차트의 오른쪽 위 모서리가 캔버스의 오른쪽 위 모서리에 맞춰지도록 매 렌더마다 `X = canvasWidth - imageWidth`, `Y = 0`으로 배치됩니다(`imageX`/`imageY`는 무시). 차트가 캔버스보다 넓으면 왼쪽이 잘립니다.
기본 제공 템플릿 12종은 `internal/wallpaper/template.go`에 정의되어 있습니다.

| ID | 이름 | Canvas | Image X | Image Y | Image Height |
|---|---|---|---|---|---|
| `1280x720` | HD (1280 × 720) | 1280 × 720 | 310 | 60 | 600 |
| `1366x768` | HD Laptop (1366 × 768) | 1366 × 768 | 327 | 60 | 648 |
| `1600x900` | HD+ (1600 × 900) | 1600 × 900 | 382 | 70 | 760 |
| `1920x1080` | Full HD (1920 × 1080) | 1920 × 1080 | 465 | 90 | 900 |
| `1920x1080-topright` | Full HD Top-Right (1920 × 1080) | 1920 × 1080 | 우상단 고정 (자동) | 0 | 1022 |
| `1920x1200` | WUXGA (1920 × 1200) | 1920 × 1200 | 454 | 140 | 920 |
| `2560x1440` | QHD (2560 × 1440) | 2560 × 1440 | 620 | 120 | 1200 |
| `2560x1600` | WQXGA (2560 × 1600) | 2560 × 1600 | 620 | 200 | 1200 |
| `3440x1440` | Ultrawide QHD (3440 × 1440) | 3440 × 1440 | 1060 | 120 | 1200 |
| `2560x1080` | Ultrawide Full HD (2560 × 1080) | 2560 × 1080 | 785 | 90 | 900 |
| `3840x1600` | Ultrawide 4K (3840 × 1600) | 3840 × 1600 | 1194 | 140 | 1320 |
| `3840x2160` | 4K UHD (3840 × 2160) | 3840 × 2160 | 930 | 180 | 1800 |

- 기본 선택 템플릿은 `1920x1080`입니다.
- X 좌표는 5×5 차트의 앨범 그리드가 대략 가운데에 오고, 오른쪽의 제목 목록이 잘리지 않도록 조정된 값입니다.
- 차트 비율이 달라지면 왼쪽 위(`imageX`, `imageY`)는 고정이고 너비만 비율에 따라 달라집니다. 캔버스보다 넓거나 높은 차트는 오른쪽/아래쪽이 잘립니다.
- `1920x1080-topright`는 높이 1022px로 차트를 키우고, 차트 비율과 관계없이 오른쪽 위 모서리에 붙입니다(아래쪽 58px는 배경으로 남음).

#### 사용자 정의 템플릿 (확장 지점)

템플릿 매니저는 데이터 폴더의 `templates/custom-templates.json` 파일(Windows: `%LOCALAPPDATA%\TopsterWallpaper\templates\custom-templates.json`, macOS: `~/Library/Caches/TopsterWallpaper/templates/custom-templates.json`)이 있으면 시작 시 읽습니다.
UI는 아직 없으며, 아래 형식의 JSON 배열을 직접 두면 템플릿 목록에 추가됩니다. 내장 템플릿과 같은 `id`는 무시됩니다.

```json
[
  {
    "id": "my-screen",
    "name": "My Screen (2880 × 1800)",
    "canvasWidth": 2880,
    "canvasHeight": 1800,
    "background": "#000000",
    "imageX": 740,
    "imageY": 150,
    "imageHeight": 1500,
    "anchor": "top-left",
    "description": "custom"
  }
]
```

`anchor`는 생략할 수 있으며, `"top-right"`로 지정하면 `imageX`/`imageY` 대신 우상단에 자동 배치됩니다.

### Wallpaper Renderer

1. 에디터의 현재 차트 DOM(`#chart`)을 원본 Topsters.org와 같은 `html2canvas`로 PNG 데이터 URL로 렌더링
   - 이때 이미지들과 배경 이미지는 Go 이미지 캐시(`internal/imagecache`)를 통해 data URL로 미리 내려받아 CORS/핫링크 문제를 피합니다
   - 미리보기용 축소 transform, 빈 칸 placeholder 표시, 이미지 `src`/배경 이미지를 복제 DOM에서 정리한 뒤 캡처합니다
2. Go(`internal/wallpaper`)에서 차트 이미지를 Catmull-Rom 보간으로 `imageHeight`에 맞게 리샘플링하고, 비율로 계산한 너비를 적용합니다
3. 템플릿 캔버스를 배경색으로 채우고 `(imageX, imageY)`에 차트를 합성합니다(캔버스 밖은 잘라냄)
4. 전체 해상도 PNG를 데이터 폴더의 `renders/wallpaper-latest.png`에 원자적으로 저장하고, 1600px JPEG 미리보기 데이터 URL을 UI에 반환합니다

### 데스크톱 통합 (Windows / macOS)

- **미리보기**: 캔버스/차트 이미지/배치 크기/위치 정보와 JPEG 미리보기, 모달에서 바로 적용/저장 가능
- **Windows 배경화면으로 적용**: 최신 렌더 PNG를 `apply-current.bmp`로 변환한 뒤 `SystemParametersInfoW(SPI_SETDESKWALLPAPER)`로 적용하고, 표시 방식은 채우기(`WallpaperStyle=10`, `TileWallpaper=0`)로 설정합니다
- **macOS 배경화면으로 적용**: 최신 렌더 PNG를 `osascript`로 System Events에 전달해 모든 데스크톱/스페이스의 배경화면으로 설정합니다. 처음 적용할 때 macOS의 System Events 자동화 권한 요청을 허용해 주세요
- **이미지 저장**: 최신 렌더 PNG를 사용자가 고른 경로에 저장
- **차트 이미지 저장**: 템플릿 없이 순수 차트 PNG 저장
- **현재 배경화면 저장**: Windows는 레지스트리 `HKCU\Control Panel\Desktop\Wallpaper` 경로(없으면 테마의 `TranscodedWallpaper`/`CachedFiles`), macOS는 System Events에서 현재 데스크톱 사진 경로를 읽어 현재 배경화면 이미지를 복사
- **오류 처리**: 렌더 전 적용, 파일 없음, 다이얼로그 오류, API 실패 등을 한국어 메시지로 반환하고 UI에 표시

> Windows에서 적용 시 `apply-current.bmp` 경로가 레지스트리에 기록됩니다. 앱 데이터 폴더를 지우면 적용했던 배경화면 파일이 사라지므로, 필요하면 "현재 배경화면 저장"으로 먼저 백업하거나 다시 생성해 적용하세요.

### 검색 소스 (API 키 불필요)

검색은 Go 백엔드(`internal/search`)가 공개 엔드포인트를 호출하고 결과를 정규화합니다.

| 종류 | 기본 소스 | 대체 소스 | 비고 |
|---|---|---|---|
| Music | iTunes Search API | Deezer API | iTunes 결과가 없거나 실패하면 Deezer 시도 |
| Books | Open Library Search API | - | 표지가 있는 항목만 반환 |
| Games | Steam Store Search API | - | `app` 타입만, 600×900 라이브러리 표지 URL 사용 |
| Movies | IMDb suggestion endpoint (비공식) | Wikipedia pageimages | IMDb는 `feature`/`movie`/`tv movie`/`tv film`만 필터링 |
| Shows | IMDb suggestion endpoint (비공식) | Wikipedia pageimages | `series`만 포함하고 `podcast` 제외 |
| Custom | 사용자 입력 이미지 URL/제목/제작자 | - | 검색 결과로 만든 뒤 클릭해 차트에 추가 |

- 모든 검색은 인터넷 연결이 필요하며, 각 서비스의 정책/응답 형식이 바뀌면 동작이 달라질 수 있습니다.
- IMDb suggestion 엔드포인트는 공식 API가 아니므로 예고 없이 변경되거나 차단될 수 있습니다. 이 경우 Wikipedia 대체 검색으로 넘어가지만, 영화 포스터가 없는 문서는 결과에서 빠질 수 있습니다.
- 검색 결과와 포스터 이미지의 저작권은 각 권리자에게 있습니다.

---

## 사용 흐름

```text
앱 실행
  → (선택) Import / Export 탭에서 .topster 불러오기
  → Add Items 탭에서 검색/커스텀 아이템 추가·교체·이동, Options 탭에서 차트 꾸미기
  → Wallpaper 탭에서 템플릿 선택
  → 미리보기 생성
  → Windows / macOS 배경화면으로 적용 / 이미지 저장
  → Import / Export 탭에서 .topster로 저장
```

---

## 프로젝트 구조

```text
Topster Wallpaper
├── main.go                         Wails 앱 진입점 (임베드된 frontend/dist, 바인딩)
├── app.go                          Wails 바인딩 API (렌더/적용/저장/가져오기/내보내기/검색/이미지 캐시)
├── app_test.go
├── internal/
│   ├── topster/                    .topster 코덱 (Base64 + zlib + JSON), 테스트/샘플 포함
│   ├── wallpaper/                  템플릿 모델/매니저, 합성 렌더러, 미리보기 JPEG
│   ├── winwallpaper/               Windows/macOS 배경화면 적용, 현재 배경화면 탐색/백업
│   ├── search/                     iTunes/Deezer/Open Library/Steam/IMDb/Wikipedia 검색
│   └── imagecache/                 원격 이미지 다운로드/디스크 캐시 → data URL
├── tools/icongen/                  앱 아이콘 절차적 생성기 (build/appicon.png)
├── frontend/
│   ├── src/components/             Topsters 기반 에디터 UI + Wallpaper/Credits/Info/미리보기 모달
│   ├── src/helpers/                차트 렌더링(html2canvas), localStorage, Topsters 2 가져오기
│   ├── src/lib/backend.ts          window.go.main.App.* 타입 래퍼
│   ├── src/store.ts                에디터(Pinia) 스토어
│   ├── src/wallpaperStore.ts       템플릿 선택/미리보기/적용/저장 상태
│   └── wailsjs/                    Wails 자동 생성 바인딩
├── build/                          appicon.png, Windows 리소스/아이콘, build/bin 출력
├── LICENSE                         AGPL-3.0 원문
├── NOTICE                          제3자 구성요소 및 라이선스 고지
└── impl.md                         요구사항/구현 계획 문서
```

### Wails 바인딩 (`app.go`)

| 메서드 | 설명 |
|---|---|
| `GetAppInfo()` | 이름/버전/데이터 폴더/라이선스 정보 |
| `GetTemplates()` | 내장 + 사용자 정의 템플릿 목록 |
| `Search(query, kind)` | `music`, `books`, `games`, `movies`, `shows` 검색 |
| `FetchImageDataURL(url)` | 이미지 다운로드/캐시 후 data URL 반환 |
| `RenderWallpaper(chartImage, templateID)` | 템플릿 합성, PNG 저장, 미리보기/배치 정보 반환 |
| `ApplyLatestWallpaper()` | 최신 렌더를 Windows(BMP 변환) 또는 macOS 배경화면으로 적용 |
| `SaveWallpaperAs(suggestedName)` | 최신 렌더 PNG를 다른 이름으로 저장 |
| `SaveChartImageAs(chartImage, suggestedName)` | 순수 차트 PNG 저장 |
| `SaveCurrentWindowsWallpaper(suggestedName)` | 현재 Windows/macOS 배경화면 이미지 백업 (기존 바인딩 이름 유지) |
| `ImportTopster()` | `.topster` 열기 및 디코딩 |
| `ExportTopster(chartsJSON, suggestedName)` | 차트 목록을 `.topster`로 저장 |
| `DecodeTopster(text)` / `EncodeTopster(chartsJSON)` | 텍스트 기반 디코딩/인코딩 (진단 및 대체 경로) |

### 데이터 저장 위치

| 위치 | 내용 |
|---|---|
| `%APPDATA%\TopsterWallpaper.exe\EBWebView` (Windows) / `~/Library/WebKit/TopsterWallpaper` 등 (macOS) | 웹뷰 프로필. 차트 목록/활성 차트는 앱의 localStorage에 저장 |
| `<데이터 폴더>\renders` 또는 `<데이터 폴더>/renders` | `wallpaper-latest.png`, Windows는 `apply-current.bmp` |
| `<데이터 폴더>/images` | 검색/차트 이미지 디스크 캐시 |
| `<데이터 폴더>/templates` | `custom-templates.json` (선택) |

데이터 폴더는 Windows에서 `%LOCALAPPDATA%\TopsterWallpaper`, macOS에서 `~/Library/Caches/TopsterWallpaper`입니다.

최신 렌더 정보(`lastRender`)는 실행 중인 프로세스 메모리에만 유지됩니다. 앱을 다시 실행한 뒤에는 배경화면 적용 전에 미리보기를 다시 생성해야 합니다.

---

## 빌드 및 실행

### 요구 사항

- Windows 10/11 (WebView2 Runtime; 최신 Windows에는 기본 포함) 또는 macOS (Xcode Command Line Tools 필요)
- Go 1.27 이상 (개발 당시 `go1.27.0`)
- Node.js 24 / npm 11 (개발 당시 `v24.22.1` / `11.19.1`)
- Wails CLI v2.17.4
  ```powershell
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
  ```

### 릴리스 빌드

Windows:

```powershell
$env:Path = "C:\Users\$env:USERNAME\go\bin;$env:Path"
wails build -clean -platform windows/amd64
```

결과물: `build/bin/TopsterWallpaper.exe` (프론트엔드 `frontend/dist`가 실행 파일에 임베드됨)

macOS:

```bash
export PATH="$HOME/go/bin:$PATH"
wails build -clean -platform darwin/universal
```

결과물: `build/bin/TopsterWallpaper.app` (`platform darwin/arm64` 또는 `darwin/amd64`로 단일 아키텍처 빌드도 가능)

### 개발 모드

Windows:

```powershell
$env:Path = "C:\Users\$env:USERNAME\go\bin;$env:Path"
wails dev
```

macOS:

```bash
export PATH="$HOME/go/bin:$PATH"
wails dev
```

### 테스트 및 검사

Windows:

```powershell
go test ./...
go vet ./...
cd frontend
npm run build      # vue-tsc + vite build
```

macOS:

```bash
go test ./...
go vet ./...
cd frontend
npm run build      # vue-tsc + vite build
```

- Go 테스트는 네트워크 없이 실행됩니다(검색/이미지/HTTP 엔드포인트는 테스트 서버로 대체).
- `internal/topster/testdata/sample.topster`와 코덱 테스트로 JS 원본 알고리즘과의 상호 호환을 검증합니다.

### 아이콘 재생성

```powershell
go run ./tools/icongen
```

`build/appicon.png`를 다시 생성합니다. `wails build`가 이 PNG로부터 `build/windows/icon.ico`를 자동 생성합니다.

---

## 알려진 제한 사항

- **Windows / macOS 지원**: 배경화면 적용은 Windows API 또는 macOS `osascript`(System Events) 기반이며, Linux 등 다른 OS는 지원하지 않습니다. macOS에서는 첫 적용 시 자동화 권한을 허용해야 합니다.
- **단일 배경화면 적용**: Windows에서는 `SystemParametersInfoW`, macOS에서는 모든 데스크톱/스페이스에 같은 배경화면을 설정합니다. 다중 모니터별 개별 배치, 모니터 해상도 자동 감지/자동 선택은 지원하지 않습니다.
- **사용자 정의 템플릿**: JSON 파일로만 추가할 수 있고 편집 UI는 없습니다.
- **차트 잘림**: `imageX`, `imageY`는 왼쪽 위 고정 기준이라 캔버스보다 큰 차트는 오른쪽/아래쪽이 잘립니다.
- **검색**: 외부 공개 서비스에 의존하므로 오프라인에서는 동작하지 않습니다. IMDb suggestion 엔드포인트는 비공식입니다.
- **적용 후 파일 의존**: Windows에서 적용 시 `renders\apply-current.bmp`를 참조하므로 앱 데이터 폴더를 정리하면 배경화면이 비워질 수 있습니다.
- **제거된 기능**: 원본 Topsters.org의 Last.fm 가져오기 및 API 키가 필요한 외부 검색 모듈은 포함하지 않았습니다.

---

## 라이선스 및 AGPL-3.0 의무

이 프로젝트는 Topsters.org 원본 소스(AGPL-3.0)를 기반으로 수정한 파생 저작물이며, `LICENSE`의 GNU Affero General Public License v3.0 조건에 따라 배포됩니다.

### 원본 대비 주요 수정 사항

- Vue 에디터를 Wails 임베드 프론트엔드로 통합하고, Wails 바인딩(`frontend/src/lib/backend.ts`)을 추가
- 차트 이미지 렌더링을 Go 이미지 캐시/월페이퍼 렌더러와 연결하고, 미리보기 모달·Wallpaper 탭·한국어 UI/메시지 추가
- Go 기반 `.topster` 인코더/디코더(`internal/topster`) 추가 및 기존 편집기 localStorage 차트와 연동
- Go 기반 템플릿 매니저/합성 렌더러(`internal/wallpaper`), Windows 배경화면 적용/백업(`internal/winwallpaper`) 추가
- 검색을 Go 백엔드(`internal/search`)로 이전하고 IMDb/Wikipedia 영화·TV 검색 추가, Last.fm 가져오기 및 원본 외부 API 모듈 제거
- 앱 아이콘/브랜딩 변경, Credits/Info 문구 수정, 테스트 및 문서 추가

### 배포 시 유의 사항

AGPL-3.0에 따라 이 소프트웨어(수정본 포함)를 배포할 때는 다음을 준수해야 합니다.

1. `LICENSE` 원문과 저작권/라이선스 고지(`NOTICE` 포함)를 함께 제공
2. 수정 사실을 명시
3. 해당 바이너리에 대응하는 **전체 수정 소스 코드**(Go 백엔드, 프론트엔드 소스, 빌드 스크립트 포함)를 AGPL-3.0 조건으로 제공
4. 네트워크를 통해 서비스를 제공하는 경우, 사용자가 해당 소스를 다운로드할 수 있는 방법을 제공(AGPL 제13조)

이 저장소의 소스 트리 전체가 대응 소스에 해당합니다. 실행 파일만 단독으로 재배포하려는 경우에는 소스 저장소 주소나 소스 사본을 함께 제공해야 합니다.

제3자 구성요소 및 데이터 소스에 대한 고지는 `NOTICE` 파일을 참고하세요.
