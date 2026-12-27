import type { SearchResult } from '../types'
import { backend } from '../lib/backend'

export async function searchItems(query: string, kind: string): Promise<SearchResult[]> {
  const trimmed = query.trim()
  if (!trimmed) {
    return []
  }
  return backend.search(trimmed, kind)
}
