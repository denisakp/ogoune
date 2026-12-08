import { z } from 'zod'

export const locationSchema = z.object({
  name: z.string().trim().min(1, 'Required').max(200, 'At most 200 characters'),
})
export type LocationInput = z.infer<typeof locationSchema>

/** Majority default: floor(n/2)+1 locations must fail. */
export function defaultRequired(count: number): number {
  return Math.floor(count / 2) + 1
}

export const monitorLocationsSchema = z
  .object({
    locations: z
      .array(z.object({ id: z.string().min(1), allow_credentials: z.boolean() }))
      .min(1, 'Select at least one location'),
    required: z.number().int().optional(),
  })
  .superRefine((d, ctx) => {
    if (d.required === undefined) return
    if (d.required < 1 || d.required > d.locations.length) {
      ctx.addIssue({
        code: 'custom',
        path: ['required'],
        message: `Must be between 1 and ${d.locations.length}`,
      })
    }
  })
export type MonitorLocationsInput = z.infer<typeof monitorLocationsSchema>
