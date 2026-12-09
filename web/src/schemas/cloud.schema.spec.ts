import { describe, expect, it } from 'vitest'
import {
  createConnectionSchema,
  importOptionsSchema,
  renameConnectionSchema,
  rotateTokenSchema,
} from './cloud.schema'

describe('cloud schemas', () => {
  it('accepts a valid connection', () => {
    expect(
      createConnectionSchema.safeParse({ provider: 'cloudflare', name: ' A ', token: 't' }).success,
    ).toBe(true)
  })
  it('rejects missing provider, name and token', () => {
    const r = createConnectionSchema.safeParse({ provider: '', name: '  ', token: '' })
    expect(r.success).toBe(false)
    expect(r.error!.issues.map((i) => i.path[0]).sort()).toEqual(['name', 'provider', 'token'])
  })
  it('requires a token to rotate and a name to rename', () => {
    expect(rotateTokenSchema.safeParse({ token: '' }).success).toBe(false)
    expect(renameConnectionSchema.safeParse({ name: 'x'.repeat(201) }).success).toBe(false)
  })
  it('validates import options', () => {
    expect(importOptionsSchema.safeParse({ interval: 60, timeout: 10 }).success).toBe(true)
    expect(importOptionsSchema.safeParse({ interval: 0, timeout: 1.5 }).success).toBe(false)
  })
})
