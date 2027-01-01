/**
 * Oldest first. Times are sent to the second; the identifiers are ULIDs, which
 * keep the order of entries written within the same second.
 */
export function oldestFirst(
  a: { id: string; created_at: string },
  b: { id: string; created_at: string },
): number {
  const byTime = new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
  return byTime || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0)
}
