import type { SearchTypes } from '../types'

export function isValidSearchType(str: string): str is SearchTypes {
  return ['music', 'books', 'games', 'movies', 'shows', 'custom'].includes(str)
}
