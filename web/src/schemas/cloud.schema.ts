import { z } from 'zod'

const name = z.string().trim().min(1, 'Required').max(200, 'At most 200 characters')
const token = z.string().min(1, 'Required').max(4096, 'Token is too long')

export const createConnectionSchema = z.object({
  provider: z.string().min(1, 'Select a provider'),
  name,
  token,
})
export type CreateConnectionInput = z.infer<typeof createConnectionSchema>

export const rotateTokenSchema = z.object({ token })
export const renameConnectionSchema = z.object({ name })

export const importOptionsSchema = z.object({
  interval: z.number({ required_error: 'Required', invalid_type_error: 'Required' }).int('Whole seconds only').min(1, 'At least 1 second'),
  timeout: z.number({ required_error: 'Required', invalid_type_error: 'Required' }).int('Whole seconds only').min(1, 'At least 1 second'),
})
export type ImportOptionsInput = z.infer<typeof importOptionsSchema>
