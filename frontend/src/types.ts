export interface ChartItem {
  title: string
  creator?: string
  coverURL: string
}

export interface ChartSize {
  x: number
  y: number
}

export enum BackgroundTypes {
  Color = 'color',
  Image = 'image',
}

export enum SearchTypes {
  Music = 'music',
  Books = 'books',
  Games = 'games',
  Movies = 'movies',
  Shows = 'shows',
  Custom = 'custom',
}

export interface Chart {
  backgroundUrl: string
  backgroundColor: string
  backgroundType: BackgroundTypes
  title: string
  items: Array<ChartItem | null>
  size: ChartSize
  showNumbers: boolean
  showTitles: boolean
  gap: number
  font?: string
  textColor?: string
  shadows?: boolean
  roundCorners: boolean
  // Unknown fields from imported .topster files are preserved at runtime.
  [key: string]: unknown
}

export interface StoredChart {
  timestamp: number
  data: Chart
  [key: string]: unknown
}

export interface OldStoredChart {
  timestamp: number
  uuid: string
  name: string | null
  data: Chart
  currentlyActive: boolean
}

export interface PreMigrationChart extends Chart {
  background?: {
    type?: BackgroundTypes
    value?: string
    img?: HTMLImageElement | null
  }
}

export interface StoredPremigrationChart {
  timestamp: number
  data: PreMigrationChart
}

export interface StoredCharts {
  [uuid: string]: StoredChart
}

export interface LocalStorageContent {
  activeTab: SearchTypes
  charts: StoredCharts
  currentlyActive: string
}

// Normalized search result returned by the Go backend.
export interface SearchResult {
  id: string
  title: string
  creator?: string
  coverUrl: string
  source?: string
}

export type Period = 'overall' | '7day' | '1month' | '3month' | '6month' | '12month'

export enum Tabs {
  AddItems = 'Add Items',
  Options = 'Options',
  Wallpaper = 'Wallpaper',
  ImportsExports = 'Import / Export',
  Info = 'Info',
}
