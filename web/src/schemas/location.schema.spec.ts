import { describe, expect, it } from 'vitest'
import { defaultRequired, locationSchema, monitorLocationsSchema } from './location.schema'

const loc = (id: string) => ({ id, allow_credentials: false })

describe('locationSchema', () => {
  it('requires a name', () => {
    expect(locationSchema.safeParse({ name: '  ' }).success).toBe(false)
    expect(locationSchema.safeParse({ name: 'Paris' }).success).toBe(true)
  })
  it('caps the name length', () => {
    expect(locationSchema.safeParse({ name: 'a'.repeat(201) }).success).toBe(false)
  })
})

describe('monitorLocationsSchema', () => {
  it('requires at least one location', () => {
    expect(monitorLocationsSchema.safeParse({ locations: [] }).success).toBe(false)
  })
  it('accepts an omitted required', () => {
    expect(monitorLocationsSchema.safeParse({ locations: [loc('main')] }).success).toBe(true)
  })
  it('rejects required out of range', () => {
    const base = { locations: [loc('main'), loc('a')] }
    expect(monitorLocationsSchema.safeParse({ ...base, required: 0 }).success).toBe(false)
    expect(monitorLocationsSchema.safeParse({ ...base, required: 3 }).success).toBe(false)
    expect(monitorLocationsSchema.safeParse({ ...base, required: 2 }).success).toBe(true)
  })
  it('defaultRequired is a majority', () => {
    expect([1, 2, 3, 4, 5].map(defaultRequired)).toEqual([1, 2, 2, 3, 3])
  })
})
